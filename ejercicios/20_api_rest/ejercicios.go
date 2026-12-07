//go:build !solucion

package api

import "net/http"

// Ejercicio 20.1 — ResponderJSON
//
// Escribí una respuesta JSON:
//  1. w.Header().Set("Content-Type", "application/json")
//  2. w.WriteHeader(status)
//  3. json.NewEncoder(w).Encode(v)
//
// (El orden importa: los headers van ANTES de WriteHeader.)
func ResponderJSON(w http.ResponseWriter, status int, v any) {
	// TODO: implementar
}

// Ejercicio 20.2 — ResponderError
//
// Elegí el código de estado según el error (usá errors.Is) y respondé con
// ResponderJSON(w, status, RespuestaError{Error: mensaje}):
//
//	ErrDatosInvalidos, ErrImporteInvalido => 400, mensaje = err.Error()
//	ErrCuentaInexistente                  => 404, mensaje = err.Error()
//	ErrCuentaExistente                    => 409, mensaje = err.Error()
//	ErrSaldoInsuficiente                  => 422, mensaje = err.Error()
//	cualquier otro                        => 500, mensaje = "error interno"
//	                                         (nunca muestres el detalle de un error interno)
//
// Constantes útiles: http.StatusBadRequest, http.StatusNotFound, http.StatusConflict,
// http.StatusUnprocessableEntity, http.StatusInternalServerError.
func ResponderError(w http.ResponseWriter, err error) {
	// TODO: implementar
}

// Ejercicio 20.3 — Rutas
//
// Armá un http.NewServeMux() con estas rutas y devolvelo:
//
//	GET  /cuentas                         -> s.Listar
//	GET  /cuentas/{numero}                -> s.Consultar
//	POST /cuentas                         -> s.Crear
//	POST /cuentas/{numero}/depositos      -> s.Depositar
//	POST /cuentas/{numero}/extracciones   -> s.Extraer
//
// Ejemplo: mux.HandleFunc("GET /cuentas/{numero}", s.Consultar)
func (s *Servidor) Rutas() http.Handler {
	// TODO: implementar
	return http.NewServeMux()
}

// Ejercicio 20.4 — Listar
//
// 200 con el array de cuentas de s.almacen.Listar(). Error => ResponderError.
func (s *Servidor) Listar(w http.ResponseWriter, r *http.Request) {
	// TODO: implementar
}

// Ejercicio 20.5 — Consultar
//
// numero := r.PathValue("numero"). 200 con la cuenta, o el error (404).
func (s *Servidor) Consultar(w http.ResponseWriter, r *http.Request) {
	// TODO: implementar
}

// Ejercicio 20.6 — Crear
//
// Leé el JSON del cuerpo en una Cuenta. Si el JSON es inválido =>
// ResponderError(w, ErrDatosInvalidos). Si no, s.almacen.Alta(c): con error
// => ResponderError; si salió bien => 201 con la cuenta creada.
func (s *Servidor) Crear(w http.ResponseWriter, r *http.Request) {
	// TODO: implementar
}

// Ejercicio 20.7 — Depositar
//
// Leé un PedidoImporte del cuerpo (JSON inválido => ErrDatosInvalidos) y llamá a
// s.almacen.Depositar(numero, importe). 200 con la cuenta actualizada, o el error.
func (s *Servidor) Depositar(w http.ResponseWriter, r *http.Request) {
	// TODO: implementar
}

// Ejercicio 20.8 — Extraer
//
// Igual que Depositar pero con s.almacen.Extraer (saldo insuficiente => 422).
func (s *Servidor) Extraer(w http.ResponseWriter, r *http.Request) {
	// TODO: implementar
}
