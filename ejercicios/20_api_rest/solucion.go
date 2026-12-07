//go:build solucion

package api

import (
	"encoding/json"
	"errors"
	"net/http"
)

func ResponderJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func ResponderError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	switch {
	case errors.Is(err, ErrDatosInvalidos), errors.Is(err, ErrImporteInvalido):
		status = http.StatusBadRequest
	case errors.Is(err, ErrCuentaInexistente):
		status = http.StatusNotFound
	case errors.Is(err, ErrCuentaExistente):
		status = http.StatusConflict
	case errors.Is(err, ErrSaldoInsuficiente):
		status = http.StatusUnprocessableEntity
	}
	mensaje := "error interno"
	if status != http.StatusInternalServerError {
		mensaje = err.Error()
	}
	ResponderJSON(w, status, RespuestaError{Error: mensaje})
}

func (s *Servidor) Rutas() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /cuentas", s.Listar)
	mux.HandleFunc("GET /cuentas/{numero}", s.Consultar)
	mux.HandleFunc("POST /cuentas", s.Crear)
	mux.HandleFunc("POST /cuentas/{numero}/depositos", s.Depositar)
	mux.HandleFunc("POST /cuentas/{numero}/extracciones", s.Extraer)
	return mux
}

func (s *Servidor) Listar(w http.ResponseWriter, r *http.Request) {
	lista, err := s.almacen.Listar()
	if err != nil {
		ResponderError(w, err)
		return
	}
	ResponderJSON(w, http.StatusOK, lista)
}

func (s *Servidor) Consultar(w http.ResponseWriter, r *http.Request) {
	c, err := s.almacen.Buscar(r.PathValue("numero"))
	if err != nil {
		ResponderError(w, err)
		return
	}
	ResponderJSON(w, http.StatusOK, c)
}

func (s *Servidor) Crear(w http.ResponseWriter, r *http.Request) {
	var c Cuenta
	if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
		ResponderError(w, ErrDatosInvalidos)
		return
	}
	if err := s.almacen.Alta(c); err != nil {
		ResponderError(w, err)
		return
	}
	ResponderJSON(w, http.StatusCreated, c)
}

func (s *Servidor) mover(w http.ResponseWriter, r *http.Request, operar func(string, int64) (Cuenta, error)) {
	var p PedidoImporte
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		ResponderError(w, ErrDatosInvalidos)
		return
	}
	c, err := operar(r.PathValue("numero"), p.Importe)
	if err != nil {
		ResponderError(w, err)
		return
	}
	ResponderJSON(w, http.StatusOK, c)
}

func (s *Servidor) Depositar(w http.ResponseWriter, r *http.Request) {
	s.mover(w, r, s.almacen.Depositar)
}

func (s *Servidor) Extraer(w http.ResponseWriter, r *http.Request) {
	s.mover(w, r, s.almacen.Extraer)
}
