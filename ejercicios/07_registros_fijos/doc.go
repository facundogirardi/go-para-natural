// Package registros — Módulo 07: Work files de registros de ancho fijo.
//
// # El layout del work file CLIENTES
//
//	1 #REGISTRO (A39)                       posiciones (base 1)
//	1 REDEFINE #REGISTRO
//	  2 #ID     (N6)                        1 - 6
//	  2 #NOMBRE (A20)                       7 - 26
//	  2 #SIGNO  (A1)                        27       ('+' o '-')
//	  2 #SALDO  (N9.2)                      28 - 38  (11 dígitos, los 2 últimos decimales)
//	  2 #ESTADO (A1)                        39       ('A' activo, 'B' baja)
//
// Largo total: 39. Ejemplo de registro (los puntos son espacios):
//
//	000042JUAN PEREZ..........+00000123450A
//	└─ID─┘└──────NOMBRE──────┘└──SALDO───┘└ESTADO
//
// Go no tiene REDEFINE: se lee la línea como texto y cada campo se corta y se
// convierte a mano (eso es ParsearCliente). Para un campo de posición P y
// largo L (base 1): linea[P-1 : P-1+L].
//
// # De Natural a Go
//
//	Natural                                Go
//	-------------------------------------  -------------------------------------------
//	DEFINE WORK FILE 1 'clientes.dat'      f, err := os.Open("clientes.dat")
//	                                       defer f.Close()
//	READ WORK FILE 1 #REGISTRO             sc := bufio.NewScanner(f)
//	  ...                                  for sc.Scan() { linea := sc.Text() ... }
//	  AT END OF FILE ... END-ENDFILE       (lo que va después del for; revisar sc.Err())
//	END-WORK
//	DEFINE WORK FILE 2 'salida.dat'        g, err := os.Create("salida.dat")
//	                                       w := bufio.NewWriter(g)
//	WRITE WORK FILE 2 #SALIDA              fmt.Fprintln(w, salida)
//	CLOSE WORK FILE 2                      w.Flush(); g.Close()   // ¡sin Flush se pierde lo último!
//	ON ERROR / *ERROR-NR                   el error que devuelve cada función (y sc.Err())
//
// En el batch los work files se asignan en el JCL (//CMWKF01 DD ...). En Go
// el programa recibe la ruta del archivo (por parámetro, módulo 19).
//
// # io.Reader e io.Writer
//
// Las funciones de este módulo no reciben un nombre de archivo sino un io.Reader
// o un io.Writer: "cualquier cosa de la que se pueda leer/escribir" (un archivo,
// un string en memoria, una conexión de red...). Así se pueden probar sin tocar
// el disco: en los tests usamos strings.NewReader y strings.Builder.
//
// # Cómo practicar
//
//	go test ./ejercicios/07_registros_fijos/
//
// Hay un programa de ejemplo que usa este layout en ejemplos/02_batch_listado.
package registros
