// Package api — Módulo 20: Un servicio REST con net/http.
//
// # ¿Qué es esto, visto desde el mainframe?
//
// Una API REST es como un programa Natural online con mapas, pero en vez de
// una pantalla 3270 el "cliente" es otro programa (una web, una app, otro
// sistema) que manda un pedido HTTP y recibe JSON.
//
//	Natural online                          HTTP / REST
//	--------------------------------------  ----------------------------------------------
//	Opción del menú / programa a ejecutar   método + ruta:  GET /cuentas/1001
//	Mapa de entrada (campos que tipea)      cuerpo del pedido en JSON {"importe": 500}
//	Mapa de salida                          cuerpo de la respuesta en JSON
//	Mensaje de error (REINPUT)              código de estado HTTP + {"error": "..."}
//	Programa que atiende la opción          un "handler": func(w http.ResponseWriter, r *http.Request)
//	Menú (DECIDE ON #OPCION ... FETCH)      el "mux": mux.HandleFunc("GET /cuentas/{numero}", s.Consultar)
//
//	Natural online                          Go
//	--------------------------------------  ----------------------------------------------
//	INPUT USING MAP 'CTAMAP'                json.NewDecoder(r.Body).Decode(&pedido)
//	#NUMERO tipeado en el mapa              r.PathValue("numero")  (viene en la URL)
//	REINPUT 'SALDO INSUFICIENTE'            ResponderError(w, ErrSaldoInsuficiente)  → 422
//	  MARK *#IMPORTE
//	WRITE USING MAP / mapa de salida        ResponderJSON(w, http.StatusOK, cuenta)
//	DECIDE ON *PF-KEY (PF5 = alta...)       el método HTTP: GET consulta, POST alta/operación
//	END TRANSACTION                         tx.Commit() (examen 6, con SQLite)
//
// Una diferencia importante: en Natural online el programa "conversa" con la
// terminal (INPUT, REINPUT, volver a pedir). Un handler HTTP atiende UN pedido
// y termina: recibe, procesa, responde. Si hay un error, responde el error y
// es el cliente quien decide volver a intentar.
//
// # Códigos de estado que usamos
//
//	200 OK                    consulta o actualización exitosa
//	201 Created               alta exitosa
//	400 Bad Request           datos inválidos (JSON roto, importe <= 0, campos vacíos)
//	404 Not Found             la cuenta no existe
//	409 Conflict              la cuenta ya existe
//	422 Unprocessable Entity  regla de negocio: saldo insuficiente
//	500 Internal Server Error cualquier otro error (no se muestra el detalle)
//
// # Lo mínimo de net/http
//
//	mux := http.NewServeMux()
//	mux.HandleFunc("GET /cuentas/{numero}", s.Consultar)   // método + patrón
//	...
//	func (s *Servidor) Consultar(w http.ResponseWriter, r *http.Request) {
//	    numero := r.PathValue("numero")                    // la parte {numero} de la ruta
//	    var pedido Pedido
//	    json.NewDecoder(r.Body).Decode(&pedido)             // leer el JSON que mandaron
//	    w.Header().Set("Content-Type", "application/json")  // antes de WriteHeader
//	    w.WriteHeader(http.StatusOK)                        // el código de estado
//	    json.NewEncoder(w).Encode(respuesta)                // el JSON de respuesta
//	}
//	http.ListenAndServe(":8080", mux)                      // levantar el servidor
//
// Cada pedido se atiende en su propia goroutine: por eso el almacén en memoria
// usa un sync.Mutex (módulo 13).
//
// # La interface Almacen
//
// El servidor no sabe DÓNDE están los datos: usa la interface Almacen
// (módulo 10). En este módulo usamos AlmacenMemoria; en el examen 6 vas a
// escribir uno con SQLite y el servidor no cambia.
//
// # Probarlo "en vivo"
//
//	go run ./ejercicios/20_api_rest/cmd/servidor
//
// y en otra terminal (PowerShell):
//
//	curl.exe http://localhost:8080/cuentas
//	curl.exe http://localhost:8080/cuentas/1001
//	curl.exe -X POST http://localhost:8080/cuentas/1001/depositos -d '{\"importe\": 5000}'
//	curl.exe -X POST http://localhost:8080/cuentas -d '{\"numero\":\"3001\",\"titular\":\"NUEVA\",\"saldo\":0}'
//
// # Cómo practicar
//
//	go test ./ejercicios/20_api_rest/
//
// Los tests usan net/http/httptest: simulan pedidos sin abrir ningún puerto.
package api
