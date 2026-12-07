// Package errores — Módulo 09: Manejo de errores (ON ERROR, *ERROR-NR, IF NO RECORDS FOUND).
//
// # La idea
//
// En Natural los errores se manejan de dos maneras: las situaciones "de
// negocio" con cláusulas como IF NO RECORDS FOUND o AT END OF FILE, y los
// errores de ejecución con un bloque ON ERROR que mira *ERROR-NR.
// En Go NO hay ON ERROR ni excepciones: las funciones que pueden fallar
// devuelven un valor extra de tipo error, y el llamador lo revisa
// INMEDIATAMENTE, en la línea siguiente.
//
//	Natural                                Go
//	-------------------------------------  ------------------------------------------
//	FIND CLIENTES WITH ID = #ID            cli, err := buscar(id)
//	  IF NO RECORDS FOUND                  if errors.Is(err, ErrNoExiste) {
//	    REINPUT 'NO EXISTE'                    return fmt.Errorf("buscar %d: %w", id, err)
//	  END-NOREC                            }
//	ON ERROR                               if err != nil {
//	  IF *ERROR-NR = 3009 ...                  ...                // después de CADA llamada
//	END-ERROR                              }
//	*ERROR-NR / *ERROR-LINE                err.Error() (el texto, con el contexto agregado)
//	BACKOUT TRANSACTION                    validar antes de modificar, o tx.Rollback() (módulo 17)
//	TERMINATE 8                            os.Exit(8), sólo en main (módulo 19)
//
// La gran diferencia con ON ERROR: en Natural un solo bloque atrapa los
// errores de todo el programa. En Go cada función que puede fallar devuelve su
// error y se revisa ahí mismo. Es más código, pero siempre sabés qué falló y dónde.
//
// # Las herramientas
//
//   - errors.New("texto"): crea un error. Si lo guardás en una variable
//     global (var ErrNoExiste = errors.New(...)) funciona como un número de
//     error con nombre, que el llamador puede comparar.
//   - fmt.Errorf("contexto: %w", err): ENVUELVE un error agregando contexto,
//     sin perder el original (como agregar el nombre del programa y la línea
//     al mensaje de *ERROR-NR).
//   - errors.Is(err, ErrNoExiste): ¿este error (o alguno que envuelve) es ErrNoExiste?
//   - errors.As(err, &destino): ¿hay un error de cierto TIPO? (para errores
//     con datos, como ErrorValidacion de este módulo)
//   - nil significa "sin error".
//
// # Trampa del puntero nil
//
// Si tu función devuelve error y adentro tenés "var e *ErrorValidacion" en nil,
// NO hagas "return e": el llamador va a ver un error != nil. Escribí "return nil".
//
// # panic
//
// panic existe, pero es para errores de programación (como un error NAT que
// cancela el programa), no para validar datos. En este curso no lo usamos.
//
// # Cómo practicar
//
//	go test ./ejercicios/09_errores/
package errores
