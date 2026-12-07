// Package control — Módulo 02: Estructuras de control (IF, DECIDE, FOR, REPEAT).
//
// # De Natural a Go
//
//	Natural                                 Go
//	--------------------------------------  ---------------------------------------
//	IF #A > #B                              if a > b {
//	  WRITE 'MAYOR'                             fmt.Println("MAYOR")
//	ELSE                                    } else {
//	  WRITE 'MENOR'                             fmt.Println("MENOR")
//	END-IF                                  }
//
//	DECIDE ON FIRST VALUE OF #DIA           switch dia {
//	  VALUE 1     WRITE 'LUNES'             case 1:    fmt.Println("LUNES")
//	  VALUE 6, 7  WRITE 'FINDE'             case 6, 7: fmt.Println("FINDE")
//	  NONE        WRITE 'ERROR'             default:   fmt.Println("ERROR")
//	END-DECIDE                              }
//
//	DECIDE FOR FIRST CONDITION              switch {
//	  WHEN #NOTA >= 90 ...                  case nota >= 90: ...
//	  WHEN #NOTA >= 70 ...                  case nota >= 70: ...
//	  WHEN NONE ...                         default: ...
//	END-DECIDE                              }
//
//	FOR #I = 1 TO 10                        for i := 1; i <= 10; i++ {
//	  ...                                       ...
//	END-FOR                                 }
//
//	FOR #I = 10 TO 1 STEP -1                for i := 10; i >= 1; i-- {
//
//	REPEAT UNTIL #FIN                       for !fin {
//	  ...                                       ...
//	END-REPEAT                              }
//
//	REPEAT                                  for {
//	  ...                                       ...
//	  IF #FIN ESCAPE BOTTOM END-IF              if fin { break }
//	END-REPEAT                              }
//
//	ESCAPE BOTTOM                           break      // sale del bucle
//	ESCAPE TOP                              continue   // pasa a la vuelta siguiente
//	ESCAPE ROUTINE                          return     // sale de la función
//
//	DEFINE SUBROUTINE CALCULAR ...          func calcular() { ... }
//	PERFORM CALCULAR                        calcular()
//
// # Diferencias clave
//
//   - Go tiene UN solo bucle: for. Con él se escriben FOR, REPEAT y los
//     bucles de lectura (READ / FIND son bucles en Natural; en Go son un for).
//   - En switch NO hace falta "break": cada case termina solo (no cae al
//     siguiente), igual que DECIDE FIRST. No existe el equivalente de
//     DECIDE EVERY: si querés evaluar todas, usá varios if.
//   - En Natural el NONE es obligatorio; en Go el default es opcional.
//   - Las llaves { } son obligatorias aunque haya una sola instrucción.
//   - La condición del if no lleva paréntesis.
//   - && es AND, || es OR, ! es NOT. Y la igualdad es == (con un solo = es asignación).
//
// # Cómo practicar
//
//	go test ./ejercicios/02_control/
package control
