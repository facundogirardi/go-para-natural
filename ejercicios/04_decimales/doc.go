// Package decimales — Módulo 04: Importes y decimales ((P7.2), (N7.2), ROUNDED).
//
// # El problema
//
// En Natural un campo (P9.2) o (N9.2) guarda un decimal EXACTO. Go no tiene
// un tipo decimal nativo. El tipo float64 es binario (como el formato (F8) de
// Natural) y NO es exacto:
//
//	fmt.Println(0.1 + 0.2)          // 0.30000000000000004
//	fmt.Println(0.1+0.2 == 0.3)     // false
//
// Para dinero NUNCA uses float64.
//
// # La solución más simple: enteros en centavos
//
// Guardá los importes como int64 expresados en la unidad mínima (centavos).
// Es exactamente lo que hace Natural por dentro con un (P9.2): guarda los
// dígitos y sabe que los dos últimos son decimales.
//
//	Natural                                   Go
//	----------------------------------------  ----------------------------------
//	1 #IMPORTE (P9.2)                         var importe int64   // centavos
//	#IMPORTE := 1234.56                       importe = 123456
//	ADD #IMPORTE-A TO #IMPORTE-B              b += a              // exacto
//	COMPUTE ROUNDED #IVA = #BASE * 0.21       iva = dividirRedondeando(base*2100, 10000)
//	COMPUTE #X = #A / #B  (sin ROUNDED)       x = a / b           // la división entera trunca
//	MOVE EDITED #IMP (EM=Z.ZZZ.ZZ9,99)        FormatearImporte(imp)   // ejercicio 4.4
//
// Para porcentajes usamos "puntos básicos" (basis points): 1% = 100 bp,
// 21% = 2100 bp, 8,33% = 833 bp. Así todo sigue siendo entero.
//
// # Redondeo
//
// COMPUTE ROUNDED redondea "mitad hacia arriba" alejándose del cero
// (2,5 => 3 ; -2,5 => -3). La división entera de Go TRUNCA hacia el cero
// (7/2 = 3 ; -7/2 = -3). El ejercicio DividirRedondeando implementa ROUNDED.
//
// # Edición de importes
//
// En Natural la máscara (EM=...) y el separador decimal (DC=',') formatean
// el importe solos. En Go no hay máscaras: el formato se programa
// (ejercicio FormatearImporte) o se usa una función ya hecha del proyecto.
//
// Si necesitás precisión arbitraria existe math/big (big.Int, big.Rat) y
// librerías externas como shopspring/decimal, pero para la mayoría de los
// sistemas de gestión los centavos en int64 alcanzan (±92 billones de pesos).
//
// # Cómo practicar
//
//	go test ./ejercicios/04_decimales/
package decimales
