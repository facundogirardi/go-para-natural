// Package testspropios — Módulo 15: Escribir tus propios tests.
//
// Hasta ahora los tests te los dimos hechos. En un equipo Go, escribir los
// tests es parte del trabajo: nadie acepta un cambio sin ellos.
//
// # El equivalente en el mainframe
//
// Es el "juego de pruebas" que armabas para la corrida en desarrollo: un
// archivo con casos normales, casos borde y casos de error, y el listado
// esperado para compararlo. En Go ese juego de pruebas es CÓDIGO y se corre
// con "go test" cada vez que cambiás algo.
//
// # Anatomía de un test
//
//	// archivo: algo_test.go (el nombre DEBE terminar en _test.go)
//	func TestCalcularDescuento(t *testing.T) {    // empieza con Test y recibe *testing.T
//	    got := CalcularDescuento(10000, "ORO")
//	    if got != 1500 {
//	        t.Errorf("CalcularDescuento(10000, ORO) = %d; se esperaba 1500", got)
//	    }
//	}
//
// # Tests en tabla (la forma idiomática)
//
//	casos := []struct {
//	    nombre    string
//	    importe   int64
//	    categoria string
//	    want      int64
//	}{
//	    {"oro común", 10000, "ORO", 1500},
//	    {"borde del adicional", 1000000, "", 50000},
//	    {"importe negativo", -5, "ORO", 0},
//	}
//	for _, c := range casos {
//	    if got := CalcularDescuento(c.importe, c.categoria); got != c.want {
//	        t.Errorf("%s: CalcularDescuento(%d, %q) = %d; se esperaba %d",
//	            c.nombre, c.importe, c.categoria, got, c.want)
//	    }
//	}
//
// # ¿Qué casos poner? (lo mismo que en un buen juego de pruebas batch)
//
//   - Un caso normal de cada rama (cada VALUE o WHEN del DECIDE).
//   - LOS BORDES: el valor exacto del límite y uno a cada lado (29, 30, 31).
//   - El redondeo: un caso donde la parte decimal sea exactamente ,5.
//   - Ceros, negativos, vacíos.
//   - Datos inválidos: tienen que ser rechazados.
//
// # Cómo se corrigen estos ejercicios: MUTANTES
//
// Tus funciones Verificar... reciben la función a probar como parámetro.
// El corrector las ejecuta:
//
//  1. Con la función CORRECTA: tu verificación NO debe reportar errores.
//  2. Con varios MUTANTES (copias con un error típico: un < en vez de <=,
//     un porcentaje mal, truncar en vez de redondear...): tu verificación
//     DEBE reportar al menos un error en cada uno.
//
// Si un mutante "sobrevive", el mensaje te da una pista de qué caso te falta.
// Esto se llama "mutation testing" y mide si tus tests realmente protegen.
//
// # Reportero
//
// Las verificaciones reciben un Reportero (cualquier cosa con un método
// Errorf). *testing.T lo cumple, así que también podés usarlas en tus propios
// tests:
//
//	func TestMiDescuento(t *testing.T) {
//	    VerificarCalcularDescuento(t, CalcularDescuento)
//	}
//
// # Ejercicio extra (sin corrección automática)
//
// Creá el archivo mis_test.go con un TestXxx para cada función que llame a tu
// verificación, y corré:
//
//	go test -cover ./ejercicios/15_tests_propios/
//
// "-cover" informa qué porcentaje del código ejecutaron tus tests.
// Para ver qué líneas quedaron sin probar:
//
//	go test -coverprofile=cover.out ./ejercicios/15_tests_propios/
//	go tool cover -html=cover.out
package testspropios
