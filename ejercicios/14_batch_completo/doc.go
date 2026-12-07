// Package batch — Módulo 14: Programa batch completo (work file → corte de control → listado).
//
// Este módulo junta todo: abrir un archivo REAL del disco, leerlo con lectura
// anticipada, validar y separar rechazos, hacer un corte de control de TRES
// niveles, y grabar un listado PAGINADO y un archivo de rechazos.
//
// # Work file de entrada: MOVIMIENTOS (ordenado por REGION, SUCURSAL, CUENTA)
//
//	1 #MOV (A31)                          posiciones
//	1 REDEFINE #MOV
//	  2 #REGION   (A2)                    1 - 2
//	  2 #SUCURSAL (A3)                    3 - 5
//	  2 #CUENTA   (A6)                    6 - 11
//	  2 #FECHA    (N8)   AAAAMMDD         12 - 19
//	  2 #SIGNO    (A1)   '+' o '-'        20
//	  2 #IMPORTE  (N9.2)                  21 - 31
//
// Largo total: 31. Ejemplo:  NO00100010120261101+00000150000
//
// # Lectura anticipada
//
// Con READ WORK FILE ... END-WORK, Natural te da un registro por vuelta y
// AT BREAK hace el corte. Sin AT BREAK (como en Go), el corte con bucles
// anidados necesita tener SIEMPRE leído el próximo registro. En Natural eso se
// hace con READ WORK FILE ONCE:
//
//	Natural                                   Go
//	----------------------------------------  ----------------------------------------
//	PERFORM LEER                              mov, hay, err := l.Leer()
//	REPEAT UNTIL #FIN                         for hay {
//	  #REGION-ANT := #REGION                      region := mov.Region
//	  REPEAT UNTIL #FIN                           for hay && mov.Region == region {
//	         OR #REGION NE #REGION-ANT                ...
//	    ...                                           mov, hay, err = l.Leer()
//	    PERFORM LEER                              }
//	  END-REPEAT                                  (corte de región)
//	  (corte de región)                       }
//	END-REPEAT
//
//	DEFINE SUBROUTINE LEER                    func (l *Lector) Leer() (Movimiento, bool, error)
//	  READ WORK FILE 1 ONCE #MOV
//	  AT END OF FILE
//	    #FIN := TRUE
//	  END-ENDFILE
//	END-SUBROUTINE
//
// La subrutina LEER, que además salta los registros inválidos (y los guarda
// como rechazos), es el tipo Lector de este módulo.
//
// # Listados: de Natural a Go
//
//	Natural                                   Go (tipo Listado)
//	----------------------------------------  ----------------------------------------
//	FORMAT PS=60                              lineasPorPagina
//	WRITE TITLE ... *PAGE-NUMBER              el encabezado, con l.pagina
//	AT TOP OF PAGE ... END-TOPPAGE            Imprimir lo escribe solo al empezar cada página
//	NEWPAGE                                   escribir "\f" y poner lineasEnPagina en 0
//	*LINE-COUNT                               l.lineasEnPagina
//	DEFINE PRINTER (2) OUTPUT 'CMPRT02'       otro io.Writer (el de rechazos)
//	WRITE (2) ...                             fmt.Fprintf(rechazos, ...)
//
// En Natural el paginado lo hacía el sistema. En Go hay que programarlo: eso es
// el tipo Listado (ejercicio 14.3). El "\f" (form feed) es el carácter de
// salto de página que entienden las impresoras y los visores de spool.
//
// # Archivos
//
//	DEFINE WORK FILE 1 ...  →  f, err := os.Open(ruta);   defer f.Close()
//	DEFINE PRINTER (1) ...  →  g, err := os.Create(ruta); defer g.Close()
//	                           w := bufio.NewWriter(g)    // escribe en bloques, más rápido
//	CLOSE WORK FILE / fin   →  w.Flush()  ¡sin Flush lo último no se graba!
//
// # Archivos "esperados" (golden files)
//
// Los tests comparan tu listado con testdata/listado_esperado.txt. Si falla,
// el mensaje indica la PRIMERA línea distinta. Para mirarlo entero, corré tu
// programa y compará los archivos con VS Code (clic derecho → "Compare Selected").
//
// # Orden sugerido
//
//	14.1 ParsearMovimiento → 14.2 Lector → 14.3 Listado →
//	14.4 ProcesarMovimientos → 14.5 EjecutarBatch
//
//	go test ./ejercicios/14_batch_completo/
//	go test -v -run TestLector ./ejercicios/14_batch_completo/
package batch
