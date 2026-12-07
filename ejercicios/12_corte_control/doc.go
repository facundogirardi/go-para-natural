// Package cortecontrol — Módulo 12: Corte de control y apareo (el corazón del batch).
//
// # En Natural: AT BREAK
//
// En Natural el corte de control lo hace el lenguaje. Con un archivo ORDENADO
// por SUCURSAL + CUENTA:
//
//	READ WORK FILE 1 #MOV
//	  AT BREAK OF #CUENTA
//	    WRITE 'CUENTA' OLD(#CUENTA) COUNT(#IMPORTE) SUM(#IMPORTE)
//	  END-BREAK
//	  AT BREAK OF #SUCURSAL
//	    WRITE 'SUCURSAL' OLD(#SUCURSAL) SUM(#IMPORTE)
//	  END-BREAK
//	  AT END OF DATA
//	    WRITE 'TOTAL GENERAL' TOTAL(#IMPORTE)
//	  END-ENDDATA
//	END-WORK
//
// # En Go: Go no tiene AT BREAK
//
// El corte lo programás vos, con un bucle por nivel. Cada bucle sigue
// mientras no se termine el archivo y no cambie SU clave ni la de los niveles
// de arriba:
//
//	i := 0
//	for i < len(movs) {                                  // nivel general
//	    sucursal := movs[i].Sucursal                     // OLD(#SUCURSAL)
//	    totSucursal := int64(0)                          // BEFORE BREAK PROCESSING
//	    for i < len(movs) && movs[i].Sucursal == sucursal {
//	        cuenta := movs[i].Cuenta                     // OLD(#CUENTA)
//	        totCuenta, cantidad := int64(0), 0
//	        for i < len(movs) && movs[i].Sucursal == sucursal && movs[i].Cuenta == cuenta {
//	            totCuenta += movs[i].Importe             // SUM(#IMPORTE)
//	            cantidad++                               // COUNT(#IMPORTE)
//	            i++                                      // "leer" el siguiente
//	        }
//	        // AT BREAK OF #CUENTA: usar totCuenta y cantidad
//	        totSucursal += totCuenta
//	    }
//	    // AT BREAK OF #SUCURSAL: usar totSucursal
//	    totGeneral += totSucursal
//	}
//	// AT END OF DATA: usar totGeneral                  // TOTAL(#IMPORTE)
//
// La equivalencia, punto por punto:
//
//	OLD(#CUENTA)               la clave del grupo, guardada al empezarlo
//	SUM(#IMPORTE)              un acumulador por nivel, que arranca en 0 al empezar el grupo
//	COUNT(#IMPORTE)            un contador por nivel
//	TOTAL(#IMPORTE)            el acumulador general
//	BEFORE BREAK PROCESSING    lo que va al principio de cada bucle (antes del interno)
//	AT BREAK OF ... END-BREAK  lo que va justo DESPUÉS de terminar el bucle de ese nivel
//	AT END OF DATA             lo que va después del bucle de más afuera
//
// Igual que en Natural, un cambio en el nivel superior (sucursal) también
// cierra el nivel inferior (cuenta): por eso el bucle de cuenta corta si cambia
// la cuenta O la sucursal.
//
// Escribirlo a mano tiene una ventaja: el corte funciona sobre cualquier
// origen (slice, work file, consulta SQL), y es fácil agregar niveles o
// validar la secuencia (cosa que AT BREAK no hace: si el archivo viene
// desordenado, Natural corta igual y el listado sale mal sin avisar).
//
// # Apareo (actualización de maestro)
//
// Dos work files ordenados por la misma clave (MAESTRO y NOVEDADES) se recorren
// en paralelo, con un índice para cada uno, comparando claves:
//
//	clave maestro <  clave novedad  => el maestro no tiene novedades: se copia
//	clave maestro == clave novedad  => se aplica la novedad (modificación/baja)
//	clave maestro >  clave novedad  => la novedad no tiene maestro (alta o error)
//
// Cuando uno de los dos se termina, el otro se procesa hasta el final. En Go
// se controla con los índices (i < len(maestro), j < len(novedades)).
//
// Con ADABAS muchas veces esto se resolvía leyendo las novedades y haciendo un
// FIND por cada una sobre el maestro. Con archivos planos (o en una migración)
// el apareo es la forma eficiente: una sola pasada por cada archivo.
//
// # Cómo practicar
//
//	go test ./ejercicios/12_corte_control/
package cortecontrol
