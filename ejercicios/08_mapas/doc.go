// Package mapas — Módulo 08: Mapas (tablas en memoria con acceso por clave, como un descriptor).
//
// # ¿Para qué sirve un map?
//
// En Natural, para acumular "por cliente" o "por sucursal" sin tener el
// archivo ordenado, cargás un array y lo recorrés con FOR o EXAMINE ...
// GIVING INDEX buscando la clave. Si los datos están en ADABAS, usás un
// descriptor: FIND ... WITH SUCURSAL = #S.
// En Go usás un map: una tabla clave → valor con acceso directo, en memoria.
//
//	Natural / ADABAS                         Go
//	---------------------------------------  ----------------------------------------
//	Array (A3/1:100) + EXAMINE ... INDEX     m := map[string]int64{}
//	Buscar y, si no está, agregar al final   m[clave] += importe   // si no existe, arranca en 0
//	FIND ... WITH DESCRIPTOR = #X            v, ok := m[x]
//	IF NO RECORDS FOUND                      if !ok { ... }
//	Descriptor único (UQ)                    la clave de un map no se repite nunca
//	DELETE                                   delete(m, clave)
//	FIND NUMBER / *NUMBER                    len(m)
//	HISTOGRAM CUENTAS SUCURSAL               map[sucursal]cantidad (ejercicio 8.2 con +1)
//	Recorrer todos                           for clave, valor := range m { ... }
//
// Un map vive en memoria mientras corre el programa: es una tabla de
// trabajo, no reemplaza a la base de datos (eso es el módulo 17).
//
// # Cuidado
//
//   - El ORDEN de recorrido de un map es ALEATORIO (a propósito). A diferencia
//     de READ ... BY descriptor, no vienen ordenados por la clave. Si necesitás
//     un listado ordenado: sacá las claves a un slice y ordenalo
//     (slices.Sorted(maps.Keys(m)) o sort.Strings).
//   - Un map declarado con "var m map[string]int" es nil: se puede leer pero
//     escribir produce panic. Crealo con make(map[string]int) o map[string]int{}.
//   - Los maps, igual que los slices, se pasan "por referencia": si una función
//     modifica el map, el llamador ve el cambio.
//
// # Cómo practicar
//
//	go test ./ejercicios/08_mapas/
package mapas
