// Package basedatos — Módulo 17: Bases de datos con database/sql (SQLite).
//
// Usamos SQLite porque no necesita instalar un servidor: la base es un archivo.
// El código es el mismo que usarías con PostgreSQL, DB2, Oracle o SQL Server:
// sólo cambia el "driver" y la cadena de conexión en sql.Open.
//
// # De Natural/ADABAS a Go
//
//	Natural / ADABAS                    SQL                                  Go (database/sql)
//	----------------------------------  -----------------------------------  ------------------------------------
//	DEFINE DATA ... VIEW OF CUENTAS     CREATE TABLE cuentas (...)            db.Exec(ddl)
//	Descriptor SUCURSAL                 CREATE INDEX ... ON cuentas(sucursal) db.Exec(ddl)
//	STORE CUENTAS                       INSERT INTO cuentas ...               db.Exec("INSERT ...", a, b)
//	FIND (1) CUENTAS WITH NUMERO = X    SELECT ... WHERE numero = ?           db.QueryRow(...).Scan(&a, &b)
//	IF NO RECORDS FOUND                 (ninguna fila)                        err == sql.ErrNoRows
//	FIND CUENTAS WITH SUCURSAL = X      SELECT ... WHERE sucursal = ?         rows, err := db.Query(...)
//	  SORTED BY NUMERO                    ORDER BY numero                     for rows.Next() { rows.Scan(...) }
//	UPDATE                              UPDATE cuentas SET ...                db.Exec("UPDATE ...")
//	DELETE                              DELETE FROM cuentas ...               db.Exec("DELETE ...")
//	HISTOGRAM CUENTAS SUCURSAL          SELECT sucursal, COUNT(*) ...         db.Query(...)
//	                                      GROUP BY sucursal
//	END TRANSACTION                     COMMIT                                tx.Commit()
//	BACKOUT TRANSACTION                 ROLLBACK                              tx.Rollback()
//	*ISN                                rowid / clave primaria                columna INTEGER PRIMARY KEY
//	*NUMBER (cantidad encontrada)       SELECT COUNT(*)                       QueryRow(...).Scan(&n)
//
// La tabla completa (PE/MU, superdescriptores, response codes...) está en
// docs/GUIA_NATURAL_A_GO.md, sección "Natural / ADABAS → SQL".
//
// # SQL mínimo (si sólo usaste ADABAS)
//
// En ADABAS recorrés registros uno por uno con FIND / READ. En SQL describís
// QUÉ filas querés y la base las busca:
//
//	SELECT numero, titular FROM cuentas     qué columnas y de qué tabla
//	  WHERE sucursal = ? AND saldo > 0      qué filas (como el WITH del FIND)
//	  ORDER BY numero                       en qué orden (como SORTED BY / READ BY)
//
//	SELECT sucursal, COUNT(*), SUM(saldo)   COUNT y SUM por grupo...
//	  FROM cuentas GROUP BY sucursal        ...un resultado por cada sucursal
//
//	INSERT INTO cuentas (numero, titular, sucursal, saldo) VALUES (?, ?, ?, ?)
//	UPDATE cuentas SET saldo = saldo + ? WHERE numero = ?
//	DELETE FROM cuentas WHERE numero = ?
//
// Cada "?" se reemplaza, en orden, por los valores que pasás después del SQL:
//
//	db.Exec("UPDATE cuentas SET saldo = saldo + ? WHERE numero = ?", 500, "1001")
//
// ¡Cuidado! Un UPDATE o DELETE sin WHERE modifica TODAS las filas de la tabla.
//
// # Reglas de oro
//
//  1. NUNCA armes el SQL concatenando datos ("... WHERE numero = '" + x + "'").
//     Usá parámetros "?" : db.QueryRow("SELECT ... WHERE numero = ?", x).
//     Es más seguro (evita "SQL injection") y más simple.
//
//  2. Después de db.Query, SIEMPRE: defer rows.Close() y al final revisá rows.Err().
//
//  3. Dentro de una transacción usá SIEMPRE tx (tx.Exec, tx.QueryRow), nunca db.
//     Si mezclás, esas operaciones quedan FUERA de la transacción.
//
//  4. Patrón de transacción:
//
//     tx, err := db.Begin()
//     if err != nil { return err }
//     defer tx.Rollback()          // si algo falla y salimos antes, se deshace (BACKOUT)
//     ... tx.Exec(...) ...         // cada error: return err
//     return tx.Commit()           // END TRANSACTION (después del Commit, el Rollback no hace nada)
//
// # La tabla de este módulo
//
//	cuentas(numero TEXT PRIMARY KEY, titular TEXT, sucursal TEXT, saldo INTEGER)
//	movimientos(id INTEGER PRIMARY KEY AUTOINCREMENT, numero TEXT, tipo TEXT, importe INTEGER)
//
// El esquema completo está en la constante Esquema (tipos.go).
//
// # Cómo practicar
//
//	go test ./ejercicios/17_base_datos/
//
// La primera vez tarda un poco más: se compila el driver de SQLite.
// Cada test crea su propia base en una carpeta temporal.
package basedatos
