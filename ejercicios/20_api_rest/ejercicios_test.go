package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
)

func nuevoServidorPrueba() http.Handler {
	a := NuevoAlmacenMemoria(
		Cuenta{"1001", "ANA", 10000},
		Cuenta{"1002", "BETO", 0},
		Cuenta{"2001", "CARLA", 500},
	)
	return NuevoServidor(a).Rutas()
}

// pedir simula un pedido HTTP y devuelve el código y el cuerpo.
func pedir(t *testing.T, h http.Handler, metodo, ruta, cuerpo string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(metodo, ruta, strings.NewReader(cuerpo))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func decodificar[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(rec.Body.Bytes(), &v); err != nil {
		t.Fatalf("la respuesta no es JSON válido: %q (%v)", rec.Body.String(), err)
	}
	return v
}

func verificarEstado(t *testing.T, rec *httptest.ResponseRecorder, want int) {
	t.Helper()
	if rec.Code != want {
		t.Errorf("código HTTP = %d; se esperaba %d (cuerpo: %s)", rec.Code, want, strings.TrimSpace(rec.Body.String()))
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type = %q; se esperaba \"application/json\"", ct)
	}
}

func TestResponderJSON(t *testing.T) {
	rec := httptest.NewRecorder()
	ResponderJSON(rec, http.StatusCreated, Cuenta{"1", "X", 5})
	verificarEstado(t, rec, http.StatusCreated)
	if got := rec.Body.String(); got != "{\"numero\":\"1\",\"titular\":\"X\",\"saldo\":5}\n" {
		t.Errorf("cuerpo = %q", got)
	}
}

func TestResponderError(t *testing.T) {
	casos := []struct {
		err     error
		status  int
		mensaje string
	}{
		{ErrDatosInvalidos, 400, "datos inválidos"},
		{ErrImporteInvalido, 400, "importe inválido"},
		{fmt.Errorf("envuelto: %w", ErrCuentaInexistente), 404, "envuelto: la cuenta no existe"},
		{ErrCuentaExistente, 409, "la cuenta ya existe"},
		{ErrSaldoInsuficiente, 422, "saldo insuficiente"},
		{errors.New("disco lleno en /var/secreto"), 500, "error interno"},
	}
	for _, c := range casos {
		rec := httptest.NewRecorder()
		ResponderError(rec, c.err)
		verificarEstado(t, rec, c.status)
		if got := decodificar[RespuestaError](t, rec); got.Error != c.mensaje {
			t.Errorf("ResponderError(%v): mensaje = %q; se esperaba %q", c.err, got.Error, c.mensaje)
		}
	}
}

func TestListarYConsultar(t *testing.T) {
	h := nuevoServidorPrueba()
	rec := pedir(t, h, "GET", "/cuentas", "")
	verificarEstado(t, rec, 200)
	lista := decodificar[[]Cuenta](t, rec)
	want := []Cuenta{{"1001", "ANA", 10000}, {"1002", "BETO", 0}, {"2001", "CARLA", 500}}
	if !slices.Equal(lista, want) {
		t.Errorf("GET /cuentas = %+v; se esperaba %+v", lista, want)
	}

	rec = pedir(t, h, "GET", "/cuentas/2001", "")
	verificarEstado(t, rec, 200)
	if c := decodificar[Cuenta](t, rec); c != (Cuenta{"2001", "CARLA", 500}) {
		t.Errorf("GET /cuentas/2001 = %+v", c)
	}

	rec = pedir(t, h, "GET", "/cuentas/9999", "")
	verificarEstado(t, rec, 404)
	if e := decodificar[RespuestaError](t, rec); e.Error != "la cuenta no existe" {
		t.Errorf("GET /cuentas/9999: error = %q", e.Error)
	}
}

func TestCrear(t *testing.T) {
	h := nuevoServidorPrueba()
	rec := pedir(t, h, "POST", "/cuentas", `{"numero":"3001","titular":"NUEVA","saldo":250}`)
	verificarEstado(t, rec, 201)
	if c := decodificar[Cuenta](t, rec); c != (Cuenta{"3001", "NUEVA", 250}) {
		t.Errorf("POST /cuentas devolvió %+v", c)
	}
	if rec := pedir(t, h, "GET", "/cuentas/3001", ""); rec.Code != 200 {
		t.Errorf("la cuenta creada no se encuentra después (código %d)", rec.Code)
	}

	errores := []struct {
		cuerpo string
		status int
	}{
		{`{"numero":"1001","titular":"DUPLICADA","saldo":0}`, 409},
		{`{"numero":"3002","titular":"","saldo":0}`, 400},
		{`{"numero":"3003","titular":"NEG","saldo":-1}`, 400},
		{`esto no es json`, 400},
		{`{"numero":"3004","titular":"X","saldo":"mucho"}`, 400},
	}
	for _, e := range errores {
		rec := pedir(t, h, "POST", "/cuentas", e.cuerpo)
		if rec.Code != e.status {
			t.Errorf("POST /cuentas %s: código %d; se esperaba %d", e.cuerpo, rec.Code, e.status)
		}
	}
}

func TestDepositarYExtraer(t *testing.T) {
	h := nuevoServidorPrueba()
	rec := pedir(t, h, "POST", "/cuentas/1002/depositos", `{"importe": 700}`)
	verificarEstado(t, rec, 200)
	if c := decodificar[Cuenta](t, rec); c.Saldo != 700 {
		t.Errorf("después del depósito el saldo es %d; se esperaba 700", c.Saldo)
	}
	rec = pedir(t, h, "POST", "/cuentas/1002/extracciones", `{"importe": 200}`)
	verificarEstado(t, rec, 200)
	if c := decodificar[Cuenta](t, rec); c.Saldo != 500 {
		t.Errorf("después de la extracción el saldo es %d; se esperaba 500", c.Saldo)
	}

	errores := []struct {
		ruta, cuerpo string
		status       int
	}{
		{"/cuentas/1002/extracciones", `{"importe": 501}`, 422},
		{"/cuentas/1002/depositos", `{"importe": 0}`, 400},
		{"/cuentas/1002/extracciones", `{"importe": -5}`, 400},
		{"/cuentas/9999/depositos", `{"importe": 10}`, 404},
		{"/cuentas/1002/depositos", `{importe: 10}`, 400},
	}
	for _, e := range errores {
		rec := pedir(t, h, "POST", e.ruta, e.cuerpo)
		if rec.Code != e.status {
			t.Errorf("POST %s %s: código %d; se esperaba %d", e.ruta, e.cuerpo, rec.Code, e.status)
		}
	}
	if c := decodificar[Cuenta](t, pedir(t, h, "GET", "/cuentas/1002", "")); c.Saldo != 500 {
		t.Errorf("los pedidos rechazados modificaron el saldo: %d", c.Saldo)
	}
}

func TestMetodoIncorrecto(t *testing.T) {
	h := nuevoServidorPrueba()
	if rec := pedir(t, h, "DELETE", "/cuentas/1001", ""); rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("DELETE /cuentas/1001: código %d; se esperaba 405 (¿registraste las rutas con el método, \"GET /cuentas/{numero}\"?)", rec.Code)
	}
	if rec := pedir(t, h, "GET", "/cuentas/1001/depositos", ""); rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("GET /cuentas/1001/depositos: código %d; se esperaba 405", rec.Code)
	}
}
