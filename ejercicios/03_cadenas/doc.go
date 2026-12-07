// Package cadenas — Módulo 03: Manejo de textos (COMPRESS, SEPARATE, EXAMINE, SUBSTR).
//
// # De Natural a Go
//
//	Natural                                       Go (paquete strings)
//	--------------------------------------------  ----------------------------------------
//	COMPRESS #NOMBRE #APELLIDO INTO #X            x := strings.TrimSpace(nombre) + " " +
//	                                                   strings.TrimSpace(apellido)
//	COMPRESS #A #B INTO #X LEAVING NO SPACE       x := strings.TrimSpace(a) + strings.TrimSpace(b)
//	SEPARATE #LINEA INTO #C1 #C2 #C3              partes := strings.Split(linea, ";")
//	         WITH DELIMITERS ';'
//	EXAMINE #X FOR 'A' GIVING NUMBER #N           n := strings.Count(x, "A")
//	EXAMINE #X FOR 'A' REPLACE WITH 'B'           x = strings.ReplaceAll(x, "A", "B")
//	EXAMINE #X FOR 'A' GIVING POSITION #P         p := strings.Index(x, "A")   // -1 si no está
//	EXAMINE #X TRANSLATE INTO UPPER CASE          x = strings.ToUpper(x)
//	SUBSTR(#X, 3, 4)                              x[2:6]   // ¡base 0 y fin exclusivo!
//	IF #X IS (N5)  /  IF #X = MASK(NNNNN)         recorrer y verificar '0' <= c <= '9'
//	IF #X = ' '                                   strings.TrimSpace(x) == ""
//	IF #X = SCAN 'ABC'                            strings.Contains(x, "ABC")
//	*LENGTH(#X)  (variable DYNAMIC)               len([]rune(x))
//	MOVE LEFT JUSTIFIED / RIGHT JUSTIFIED         fmt.Sprintf("%-20s", x) / fmt.Sprintf("%20s", x)
//
// # Diferencias clave
//
//   - Los índices en Go empiezan en 0 y los rangos x[desde:hasta] NO incluyen
//     'hasta'. SUBSTR(#X, 3, 4) de Natural (posición 3, largo 4) es x[2:6] en Go.
//   - Un string en Go es una secuencia de BYTES en UTF-8. La "Ñ" o la "á" ocupan
//     2 bytes. Para contar o cortar por caracteres convertí a []rune.
//   - Los strings son inmutables: las funciones devuelven un string nuevo
//     (no modifican el original como EXAMINE ... REPLACE).
//   - Un (A20) de Natural siempre viene relleno de blancos; un string de Go no.
//     Pero los datos que leés de un work file de ancho fijo sí traen el relleno:
//     ahí vas a usar mucho strings.TrimSpace / strings.TrimRight.
//   - COMPRESS hace varias cosas juntas (saca los blancos de relleno y separa
//     con un espacio). En Go cada paso es una función: TrimSpace y +.
//   - Para armar textos largos en un bucle usá strings.Builder (es más eficiente).
//
// # Cómo practicar
//
//	go test ./ejercicios/03_cadenas/
package cadenas
