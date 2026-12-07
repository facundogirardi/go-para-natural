# Guía rápida: de Natural / ADABAS a Go

Tenela abierta mientras hacés los ejercicios. Las primeras secciones sirven para la etapa 1
(módulos 01-14); desde **ADABAS → SQL** en adelante, para la etapa 2 (módulos 15-20).

## Estructura de un programa

| Natural | Go |
|---|---|
| Biblioteca (`LOGON MILIB`) | módulo: carpeta con `go.mod` |
| Objeto (programa, subprograma, LDA...) | paquete: una carpeta con archivos `.go` |
| Programa (tipo P) | `package main` + `func main() { ... }` |
| `DEFINE DATA LOCAL ... END-DEFINE` | variables declaradas dentro de las funciones, donde se usan |
| `DEFINE DATA PARAMETER` (PDA) | parámetros de la función: `func Calcular(base int64, bp int64) int64` |
| `DEFINE DATA GLOBAL` (GDA) | variables del paquete (usalas poco) |
| `LOCAL USING LDA-CLI` | `import "proyecto/clientes"` y usar el tipo `clientes.Cliente` |
| `DEFINE SUBROUTINE CALCULAR` / `PERFORM CALCULAR` | `func calcular() { ... }` / `calcular()` |
| `CALLNAT 'SUBPROG' #A #B` | `resultado, err := paquete.Funcion(a, b)` |
| `FETCH 'PROG2'` / `FETCH RETURN` | llamar a otra función (Go no "salta" de programa) |
| `STOW` / `CATALOG` | `go build` |
| `END` / `ESCAPE ROUTINE` | fin de `main` / `return` |
| `TERMINATE 8` | `os.Exit(8)` (sólo en `main`) |

## Datos

| Natural | Go |
|---|---|
| `(N5)` / `(I4)` | `int` |
| `(P7.2)` / `(N7.2)` | `int64` **en centavos** (módulo 04) |
| `(F8)` | `float64` — **nunca para importes** |
| `(A30)` | `string` (sin relleno: mide lo que mide su contenido) |
| `(A) DYNAMIC` | `string` (todos los strings de Go son dinámicos) |
| `(L)` | `bool` |
| `(D)` / `(T)` | `time.Time` (módulo 18) |
| `1 #REG` / `2 #CAMPO` (estructura de niveles) | `type Reg struct { Campo T }` |
| `(N5/1:12)` | `[12]int` (array fijo, **índice desde 0**) |
| `(A10/1:*)` + `EXPAND ARRAY` | `[]string` (slice) + `append` |
| `*OCC(#T)` | `len(t)` |
| `REDEFINE` | no hay; se corta el texto y se convierte (módulo 07) |
| `INIT <0>` / valor inicial | automático: todo nace en `0` / `""` / `false` |
| `RESET #REG` | `reg = Reg{}` |
| `CONST <21>` | `const IVA = 2100` |

## Operaciones

| Natural | Go |
|---|---|
| `#B := #A` / `MOVE #A TO #B` | `b = a` |
| `ADD #A TO #B` | `b += a` |
| `SUBTRACT 1 FROM #C` | `c--` o `c -= 1` |
| `COMPUTE #X = (#A + #B) * 2` | `x = (a + b) * 2` |
| `COMPUTE ROUNDED #X = #A / #B` | `x = (2*a + b) / (2*b)` (enteros ≥ 0; módulo 04) |
| `DIVIDE #B INTO #A GIVING #Q REMAINDER #R` | `q, r := a/b, a%b` |
| División por cero (error NAT) | chequear antes: `if b == 0 { ... }` |
| `MOVE BY NAME #REG1 TO #REG2` | `reg2 = reg1` (si son del mismo tipo) |

## Control

| Natural | Go |
|---|---|
| `IF ... ELSE ... END-IF` | `if cond { } else { }` |
| `DECIDE ON FIRST VALUE OF #X` / `VALUE 1` / `NONE` | `switch x { case 1: ... default: ... }` |
| `DECIDE FOR FIRST CONDITION` / `WHEN #A > 5` | `switch { case a > 5: ... }` |
| `FOR #I = 1 TO #N` | `for i := 1; i <= n; i++ { }` |
| `FOR #I = 1 TO *OCC(#T)` | `for i, v := range t { }` |
| `REPEAT UNTIL #FIN` | `for !fin { }` |
| `REPEAT` ... `ESCAPE BOTTOM` | `for { ... break }` |
| `ESCAPE BOTTOM` | `break` |
| `ESCAPE TOP` | `continue` |
| `ESCAPE ROUTINE` | `return` |
| `AND` / `OR` / `NOT` | `&&` / `\|\|` / `!` |
| `=` / `NE` / `GT` / `LE` | `==` / `!=` / `>` / `<=` |

## Textos

| Natural | Go |
|---|---|
| `COMPRESS #A #B INTO #C` | `c := strings.TrimSpace(a) + " " + strings.TrimSpace(b)` |
| `COMPRESS #A #B INTO #C LEAVING NO SPACE` | `c := strings.TrimSpace(a) + strings.TrimSpace(b)` |
| `SEPARATE #L INTO #A #B WITH DELIMITERS ';'` | `partes := strings.Split(l, ";")` |
| `EXAMINE #X FOR 'A' GIVING NUMBER #N` | `n := strings.Count(x, "A")` |
| `EXAMINE #X FOR 'A' REPLACE WITH 'B'` | `x = strings.ReplaceAll(x, "A", "B")` |
| `EXAMINE #X FOR 'A' GIVING POSITION #P` | `p := strings.Index(x, "A")` (−1 si no está) |
| `EXAMINE #X TRANSLATE INTO UPPER CASE` | `strings.ToUpper(x)` |
| `SUBSTR(#X, 3, 4)` | `x[2:6]` |
| `IF #X IS (N5)` / `IF #X = MASK(NNNNN)` | recorrer y verificar dígitos (módulo 03) |
| `IF #X = SCAN 'ABC'` | `strings.Contains(x, "ABC")` |
| `IF #X = ' '` | `strings.TrimSpace(x) == ""` |
| `MOVE EDITED #IMP (EM=ZZZ.ZZ9,99)` | `fmt.Sprintf` + función propia (módulo 04) |
| `WRITE #X` / `DISPLAY #X` / `PRINT #X` | `fmt.Println(x)` |

## Formato con `fmt.Sprintf`

| Verbo | Hace | En Natural |
|---|---|---|
| `%d` | entero | `WRITE #N` |
| `%05d` | entero con ceros a la izquierda, ancho 5 | `(EM=99999)` |
| `%5d` | entero alineado a la derecha, ancho 5 | `(EM=ZZZZ9)` |
| `%s` | texto | |
| `%-20s` | texto alineado a la izquierda, mínimo 20 | un `(A20)` (rellena) |
| `%-20.20s` | ídem pero además **trunca** a 20 | `MOVE` a un `(A20)` |
| `%v` / `%+v` | cualquier valor / struct con nombres de campo | para depurar |
| `%q` | texto entre comillas (muestra espacios) | para depurar |

## Work files, listados y corte de control

| Natural | Go |
|---|---|
| `DEFINE WORK FILE 1 'x.dat'` | `f, err := os.Open("x.dat")` + `defer f.Close()` |
| `READ WORK FILE 1 #REG` ... `END-WORK` | `sc := bufio.NewScanner(f); for sc.Scan() { linea := sc.Text() }` |
| `READ WORK FILE 1 ONCE #REG` | una llamada a la función de lectura (lectura anticipada, módulo 14) |
| `AT END OF FILE` | lo que va después del `for`; revisar `sc.Err()` |
| `WRITE WORK FILE 2 #REG` | `os.Create` + `bufio.NewWriter` + `fmt.Fprintln(w, ...)` |
| `CLOSE WORK FILE 2` | `w.Flush()` + `f.Close()` |
| `END-ALL` + `SORT BY ... USING` | armar un slice + `slices.SortFunc` (módulo 11) |
| `AT BREAK OF #CAMPO` | bucles anidados por nivel (módulo 12) |
| `OLD(#CAMPO)` | la clave guardada al empezar el grupo |
| `SUM(#IMP)` / `COUNT(#IMP)` / `TOTAL(#IMP)` | acumuladores y contadores propios por nivel |
| `AT END OF DATA` | lo que va después del bucle de más afuera |
| `FORMAT PS=60` | líneas por página (módulo 14) |
| `AT TOP OF PAGE` / `WRITE TITLE` | el encabezado que imprime el tipo `Listado` |
| `NEWPAGE` | escribir `"\f"` (salto de página) |
| `*PAGE-NUMBER` / `*LINE-COUNT` | contadores propios del listado |
| `DEFINE PRINTER (2)` / `WRITE (2)` | otro `io.Writer` / `fmt.Fprintf(w2, ...)` |

## Errores

| Natural | Go |
|---|---|
| `IF NO RECORDS FOUND` | `errors.Is(err, ErrNoExiste)` |
| `ON ERROR ... END-ERROR` | `if err != nil { ... }` **después de cada llamada** |
| `*ERROR-NR` / `*ERROR-LINE` | el texto del error (`err.Error()`), con el contexto que agregó cada `%w` |
| Agregar contexto al mensaje | `return fmt.Errorf("buscar cuenta %s: %w", nro, err)` |
| Error NAT que cancela el programa | `panic(...)` — sólo para errores de programación |
| `BACKOUT TRANSACTION` | validar todo antes de modificar, o `tx.Rollback()` |
| `REINPUT 'mensaje'` | devolver el error al que llamó (en HTTP: un código 400/422) |

---

# Etapa 2

## ADABAS → SQL (módulo 17, examen 5)

ADABAS no es relacional, pero la mayoría de los accesos tienen un equivalente directo en SQL.
En Go se usa `database/sql`; en el curso, con SQLite.

### Definiciones

| ADABAS / Natural | SQL / Go |
|---|---|
| Archivo ADABAS (FNR) | tabla (`CREATE TABLE cuentas (...)`) |
| DDM | el `CREATE TABLE` (la constante `Esquema` de los ejercicios) |
| Vista (`1 CTA VIEW OF CUENTAS`) | `type Cuenta struct { ... }` + las columnas del `SELECT` |
| Campo (`AA`, `AB`...) / nombre largo de la DDM | columna |
| Descriptor (DE) | índice: `CREATE INDEX idx_cuentas_sucursal ON cuentas(sucursal)` |
| Descriptor único (UQ) | `PRIMARY KEY` o `UNIQUE` → el `INSERT` duplicado da error |
| Superdescriptor | índice compuesto: `CREATE INDEX ... ON t(sucursal, numero)` |
| ISN | clave primaria (`id INTEGER PRIMARY KEY`) |
| Grupo periódico (PE) / campo múltiple (MU) | **tabla hija** con la clave del padre (ej.: `movimientos`), o un slice en el struct |
| `C*CAMPO` (cantidad de ocurrencias) | `SELECT COUNT(*)` en la tabla hija, o `len()` del slice |
| Campo nulo-suprimido (NU) | columna que admite `NULL` (`sql.NullString`) o valor por defecto |
| Campo empaquetado `(P7.2)` | `INTEGER` en centavos |

### Lectura

| Natural | SQL | Go |
|---|---|---|
| `FIND CUENTAS WITH NUMERO = #N` | `SELECT ... FROM cuentas WHERE numero = ?` | `db.QueryRow(sql, n).Scan(&c.Numero, ...)` |
| `IF NO RECORDS FOUND` | (cero filas) | `errors.Is(err, sql.ErrNoRows)` |
| `FIND ... WITH SUCURSAL = #S SORTED BY NUMERO` | `... WHERE sucursal = ? ORDER BY numero` | `rows, err := db.Query(...)` |
| `READ CUENTAS BY NUMERO STARTING FROM #N` | `... WHERE numero >= ? ORDER BY numero` | `for rows.Next() { rows.Scan(...) }` |
| `READ CUENTAS BY NUMERO FROM #A THRU #B` | `... WHERE numero BETWEEN ? AND ?` | ídem |
| `READ CUENTAS PHYSICAL` / `BY ISN` | `SELECT ... FROM cuentas` (sin `ORDER BY`) / `ORDER BY id` | ídem |
| `GET CUENTAS #ISN` | `... WHERE id = ?` | `db.QueryRow(...)` |
| `FIND NUMBER CUENTAS WITH ...` / `*NUMBER` | `SELECT COUNT(*) FROM ... WHERE ...` | `QueryRow(...).Scan(&n)` |
| `HISTOGRAM CUENTAS SUCURSAL` | `SELECT sucursal, COUNT(*) FROM cuentas GROUP BY sucursal` | ídem |
| `AT BREAK OF SUCURSAL` + `SUM(SALDO)` | `SELECT sucursal, SUM(saldo) ... GROUP BY sucursal` | (o corte de control en Go, módulo 12) |
| `*COUNTER` | — | un contador propio en el `for rows.Next()` |
| `ESCAPE BOTTOM` dentro del `READ` | `LIMIT` | `break` (con `defer rows.Close()` ya puesto) |
| `END-FIND` / `END-READ` | — | fin del `for`; después revisar `rows.Err()` |

> **Nunca** armes el SQL concatenando datos (`"... WHERE numero = '" + n + "'"`).
> Usá siempre `?` y pasá los valores aparte: es la protección contra la inyección de SQL.
> Los tests del módulo 17 lo verifican.

### Actualización y transacciones

| Natural | SQL | Go |
|---|---|---|
| `STORE CUENTAS` | `INSERT INTO cuentas (...) VALUES (?, ?, ?)` | `db.Exec(sql, ...)` |
| `FIND` / `GET` + `UPDATE` | `UPDATE cuentas SET saldo = saldo + ? WHERE numero = ?` | `res, err := tx.Exec(...)` |
| `DELETE` | `DELETE FROM cuentas WHERE numero = ?` | `tx.Exec(...)` |
| ¿se encontró el registro a actualizar? | — | `n, _ := res.RowsAffected()` (0 = no existía) |
| Record hold (registro retenido) | bloqueo de la transacción | lo maneja la base mientras dura `tx` |
| Inicio de la transacción lógica (implícito) | `BEGIN` | `tx, err := db.Begin()` + `defer tx.Rollback()` |
| `END TRANSACTION` | `COMMIT` | `tx.Commit()` |
| `BACKOUT TRANSACTION` | `ROLLBACK` | `tx.Rollback()` (o simplemente `return err`: el `defer` lo hace) |
| `END TRANSACTION` cada N registros en un batch largo | un `COMMIT` cada N | un `tx` por bloque (examen 5: uno por novedad) |
| Response code 3 (fin de datos) / 113 (ISN no existe) | sin filas | `sql.ErrNoRows` |
| Response code 198 (descriptor único duplicado) | violación de `UNIQUE` | error del `INSERT` → convertirlo en `ErrCuentaExistente` |

Patrón de una transacción en Go (como `END TRANSACTION` / `BACKOUT TRANSACTION`):

```go
tx, err := db.Begin()
if err != nil {
    return err
}
defer tx.Rollback() // si algo falla antes del Commit, se deshace todo (BACKOUT)

if _, err := tx.Exec("UPDATE cuentas SET saldo = saldo - ? WHERE numero = ?", imp, origen); err != nil {
    return err
}
if _, err := tx.Exec("UPDATE cuentas SET saldo = saldo + ? WHERE numero = ?", imp, destino); err != nil {
    return err
}
return tx.Commit() // END TRANSACTION
```

## Fechas (módulo 18)

| Natural | Go |
|---|---|
| `1 #F (D)` | `var f time.Time` |
| `*DATX` / `*TIMX` | `time.Now()` |
| `*DATN` (hoy como N8) | `time.Now().Format("20060102")` |
| `MOVE EDITED #A8 TO #D (EM=YYYYMMDD)` | `time.Parse("20060102", a8)` |
| `MOVE EDITED #D (EM=DD/MM/YYYY) TO #A10` | `t.Format("02/01/2006")` |
| `#DIAS := #D2 - #D1` | `int(t2.Sub(t1).Hours() / 24)` |
| `#D := #D + 30` | `t.AddDate(0, 0, 30)` |
| sumar meses (a mano) | `t.AddDate(0, 1, 0)` — **cuidado**: 31/01/2026 + 1 mes da 03/03/2026, no 28/02 (módulo 18) |
| `MOVE EDITED #D (EM=N(9))` (nombre del día) | `t.Weekday()` |
| tabla de feriados | `map[string]bool` con clave AAAAMMDD |
| `IF #D1 > #D2` | `t1.After(t2)`, `t1.Before(t2)`, `t1.Equal(t2)` |

> El formato de Go no usa `DD/MM/YYYY`, sino una **fecha de ejemplo**: `2006-01-02 15:04:05`
> (año 2006, mes 01, día 02, hora 15, minuto 04, segundo 05). `"20060102"` = AAAAMMDD.

## JSON y CSV (módulo 16)

| Natural | Go |
|---|---|
| `COMPRESS` armando el texto a mano | `json.Marshal(v)` / `json.NewEncoder(w).Encode(v)` |
| `SEPARATE` a mano | `json.Unmarshal(datos, &v)` |
| Nombre del campo en el JSON | etiqueta del struct: `` `json:"saldo_centavos"` `` |
| No mandar campos vacíos | `` `json:"email,omitempty"` `` |
| `PARSE XML` / `REQUEST DOCUMENT` | `encoding/xml` / `net/http` |
| `SEPARATE #L INTO ... WITH DELIMITERS ';'` | `r := csv.NewReader(f); r.Comma = ';'` |
| `COMPRESS #A #B INTO #L WITH DELIMITERS ';'` | `w := csv.NewWriter(f); w.Comma = ';'; w.Write(campos)` |
| work file de ancho fijo → JSON | parsear el registro a struct (módulo 07) y después `json.Marshal` |

> `csv` maneja solo los campos con `;` o comillas adentro; armarlo con `Split` o `+` falla en esos casos.

## Natural batch y JCL (módulo 19)

| Natural batch | Go |
|---|---|
| `//CMSYNIN DD *` con `LOGON MILIB` y el nombre del programa | `convertir.exe -entrada ... -salida ...` |
| Parámetros en `CMSYNIN` leídos con `INPUT` | `os.Args` o mejor `flag` (`flag.NewFlagSet`) |
| `//CMWKF01 DD DSN=...` | ruta recibida por flag → `os.Open(ruta)` |
| `//CMPRINT DD SYSOUT=*` (`WRITE`) | `os.Stdout` (en el ejercicio, el `io.Writer stdout`) |
| Mensajes de error | `os.Stderr` / `fmt.Fprintln(stderr, ...)` |
| `TERMINATE 0/4/8/12` (condition code) | `return 0/4/8/12` en `Ejecutar` → `os.Exit(...)` en `main` |
| `COND=(4,LT)` en el step siguiente | en el script: `if ($LASTEXITCODE -ge 8) { exit }` (PowerShell) o `\|\| exit` (bash) |

> El truco del módulo 19: toda la lógica va en `Ejecutar(args, stdout, stderr) int`, y `main` sólo hace
> `os.Exit(programa.Ejecutar(os.Args[1:], os.Stdout, os.Stderr))`. Así se puede testear sin compilar ni correr el `.exe`.

## Natural online → API REST (módulo 20, examen 6)

| Natural online | Go (`net/http`) |
|---|---|
| Menú: `DECIDE ON #OPCION` + `FETCH 'PROG'` | rutas: `mux.HandleFunc("GET /cuentas/{numero}", ...)` |
| `INPUT USING MAP 'MAPA'` | leer la petición: `json.NewDecoder(r.Body).Decode(&pedido)` |
| campos del mapa | campos del JSON (struct con etiquetas) |
| clave tipeada en el mapa (número de cuenta) | parte de la URL: `r.PathValue("numero")` |
| `WRITE USING MAP` / mapa de salida | `w.Header().Set("Content-Type", "application/json")` + `json.NewEncoder(w).Encode(resp)` |
| `REINPUT 'Saldo insuficiente' MARK *#IMPORTE` | código HTTP + JSON de error: `422 {"error": "saldo insuficiente"}` |
| Teclas PF (`*PF-KEY`): consultar, alta, modificar | método HTTP: `GET` consultar, `POST` alta/operación, `PUT` modificar, `DELETE` baja |
| Datos que sobreviven entre pantallas (GDA, `STACK`) | cada petición es independiente (sin estado); los datos están en la base |
| `END TRANSACTION` / `BACKOUT TRANSACTION` | `tx.Commit()` / `tx.Rollback()` dentro del handler |
| Record hold | `sync.Mutex` en memoria (`AlmacenMemoria`) o transacción en la base |
| Fin del programa (`END` / `FETCH` al menú) | `return` del handler |

Códigos HTTP que se usan en el curso:

| Código | Significa | En Natural sería |
|---|---|---|
| `200 OK` | todo bien | el mapa de respuesta |
| `201 Created` | se dio de alta | `STORE` + `END TRANSACTION` correctos |
| `400 Bad Request` | datos inválidos: JSON roto, campos vacíos, importe ≤ 0 | `REINPUT` por un campo mal cargado |
| `404 Not Found` | la cuenta no existe | `IF NO RECORDS FOUND` |
| `409 Conflict` | la cuenta ya existe (duplicado) | response code 198 |
| `422 Unprocessable Entity` | los datos están bien pero la regla de negocio no lo permite (saldo insuficiente) | `REINPUT` por una regla de negocio |
| `500 Internal Server Error` | error inesperado (se loguea, al usuario sólo "error interno") | un error NAT que cancela |

## Tests (módulo 15 y en todo el curso)

| Natural | Go |
|---|---|
| Correr el job de prueba con work files de test y mirar el listado | `go test ./carpeta/` |
| Archivos de prueba en un dataset de test | carpeta `testdata/` (Go la ignora al compilar) |
| Comparar el listado con uno "bueno" guardado | golden file: `testdata/listado_esperado.txt` + comparar con el generado |
| Casos de prueba en una planilla | **tabla de tests**: `[]struct{ entrada, esperado }` + `for` |
| `WRITE` / `DISPLAY` para depurar | `t.Logf(...)` (se ve con `go test -v`) |
| Un caso que falló | `t.Errorf("Funcion(%v) = %v; se esperaba %v", ...)` |
| Archivo ADABAS de test aparte | `t.TempDir()` + una base SQLite nueva por test |
| Probar el online desde la terminal | `httptest.NewRecorder()` / `httptest.NewServer(...)` |

## Comandos de Go que vas a usar

| Comando | Para qué |
|---|---|
| `go run ./carpeta` | compilar y ejecutar un programa (como `RUN` en Natural) |
| `go build -o prog.exe ./carpeta` | generar el ejecutable (como `STOW`) |
| `go test ./carpeta/` | correr los tests |
| `go test -v -run NombreTest ./carpeta/` | un test, con detalle |
| `go vet ./...` | revisar errores comunes (como `CHECK`) |
| `gofmt -w .` | formatear el código (VS Code lo hace al guardar) |
| `go doc strings.Split` | ver la documentación de una función |
| `go doc ./ejercicios/04_decimales` | ver la teoría de un módulo desde la terminal |
