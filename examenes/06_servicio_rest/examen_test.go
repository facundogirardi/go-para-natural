package servicio

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"
)

func nuevaDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := AbrirBase(filepath.Join(t.TempDir(), "servicio.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

// almacenConDatos crea el almacén con dos cuentas cargadas directamente por SQL.
func almacenConDatos(t *testing.T) (*AlmacenSQLite, *sql.DB) {
	t.Helper()
	db := nuevaDB(t)
	a, err := NuevoAlmacenSQLite(db)
	if err != nil || a == nil {
		t.Fatalf("NuevoAlmacenSQLite = (%v, %v)", a, err)
	}
	if _, err := db.Exec("INSERT INTO cuentas VALUES ('1001','ANA',10000), ('1002','BETO',0)"); err != nil {
		t.Fatalf("no se pudieron insertar cuentas de prueba (¿NuevoAlmacenSQLite creó las tablas?): %v", err)
	}
	return a, db
}

func saldoDB(t *testing.T, db *sql.DB, numero string) int64 {
	t.Helper()
	var s int64
	db.QueryRow("SELECT saldo FROM cuentas WHERE numero = ?", numero).Scan(&s)
	return s
}

func contarMovs(db *sql.DB) int {
	var n int
	db.QueryRow("SELECT COUNT(*) FROM movimientos").Scan(&n)
	return n
}

// ---------- Parte A ----------

func TestP15_AlmacenAltaBuscar(t *testing.T) {
	a, _ := almacenConDatos(t)
	if err := a.Alta(Cuenta{"2001", "CARLA", 500}); err != nil {
		t.Fatalf("Alta devolvió error: %v", err)
	}
	if c, err := a.Buscar("2001"); err != nil || c != (Cuenta{"2001", "CARLA", 500}) {
		t.Errorf("Buscar(2001) = (%+v, %v)", c, err)
	}
	errores := []struct {
		c    Cuenta
		want error
	}{
		{Cuenta{"1001", "OTRA", 0}, ErrCuentaExistente},
		{Cuenta{"", "SIN NUMERO", 0}, ErrDatosInvalidos},
		{Cuenta{"3001", "  ", 0}, ErrDatosInvalidos},
		{Cuenta{"3002", "NEG", -1}, ErrDatosInvalidos},
	}
	for _, e := range errores {
		if err := a.Alta(e.c); !errors.Is(err, e.want) {
			t.Errorf("Alta(%+v) error = %v; se esperaba %v", e.c, err, e.want)
		}
	}
	if c, err := a.Buscar("9999"); !errors.Is(err, ErrCuentaInexistente) || c != (Cuenta{}) {
		t.Errorf("Buscar(9999) = (%+v, %v); se esperaba ErrCuentaInexistente", c, err)
	}
}

func TestP20_AlmacenMover(t *testing.T) {
	a, db := almacenConDatos(t)
	c, err := a.Mover("1002", PedidoMovimiento{"D", 700, "DEPOSITO"})
	if err != nil || c != (Cuenta{"1002", "BETO", 700}) {
		t.Errorf("Mover(D 700) = (%+v, %v); se esperaba ({1002 BETO 700}, nil)", c, err)
	}
	c, err = a.Mover("1001", PedidoMovimiento{"E", 10000, ""})
	if err != nil || c.Saldo != 0 {
		t.Errorf("Mover(E 10000) = (%+v, %v); se esperaba saldo 0", c, err)
	}
	errores := []struct {
		numero string
		p      PedidoMovimiento
		want   error
	}{
		{"1002", PedidoMovimiento{"E", 701, ""}, ErrSaldoInsuficiente},
		{"9999", PedidoMovimiento{"D", 1, ""}, ErrCuentaInexistente},
		{"1002", PedidoMovimiento{"X", 1, ""}, ErrDatosInvalidos},
		{"1002", PedidoMovimiento{"D", 0, ""}, ErrDatosInvalidos},
	}
	for _, e := range errores {
		if c, err := a.Mover(e.numero, e.p); !errors.Is(err, e.want) || c != (Cuenta{}) {
			t.Errorf("Mover(%s, %+v) = (%+v, %v); se esperaba (Cuenta{}, %v)", e.numero, e.p, c, err, e.want)
		}
	}
	if s1, s2 := saldoDB(t, db, "1001"), saldoDB(t, db, "1002"); s1 != 0 || s2 != 700 {
		t.Errorf("saldos en la base = %d y %d; se esperaba 0 y 700 (los rechazos no deben modificar)", s1, s2)
	}
	if n := contarMovs(db); n != 2 {
		t.Errorf("hay %d movimientos en la base; se esperaban 2", n)
	}
}

func TestP10_AlmacenMovimientos(t *testing.T) {
	a, _ := almacenConDatos(t)
	a.Mover("1001", PedidoMovimiento{"D", 100, "UNO"})
	a.Mover("1002", PedidoMovimiento{"D", 5, "OTRA CUENTA"})
	a.Mover("1001", PedidoMovimiento{"E", 40, "DOS"})
	got, err := a.Movimientos("1001")
	want := []Movimiento{{1, "D", 100, "UNO"}, {3, "E", -40, "DOS"}}
	if err != nil || !slices.Equal(got, want) {
		t.Errorf("Movimientos(1001) = (%+v, %v); se esperaba %+v", got, err, want)
	}
	a.Alta(Cuenta{"3000", "SIN MOVS", 0})
	if got, err := a.Movimientos("3000"); err != nil || got == nil || len(got) != 0 {
		t.Errorf("Movimientos(3000) = (%#v, %v); se esperaba slice vacío (no nil)", got, err)
	}
	if _, err := a.Movimientos("9999"); !errors.Is(err, ErrCuentaInexistente) {
		t.Errorf("Movimientos(9999) error = %v; se esperaba ErrCuentaInexistente", err)
	}
}

// ---------- Parte B ----------

func pedir(h http.Handler, metodo, ruta, cuerpo string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(metodo, ruta, strings.NewReader(cuerpo)))
	return rec
}

func esperar(t *testing.T, rec *httptest.ResponseRecorder, descripcion string, status int, destino any) {
	t.Helper()
	if rec.Code != status {
		t.Errorf("%s: código %d; se esperaba %d (cuerpo: %s)", descripcion, rec.Code, status, strings.TrimSpace(rec.Body.String()))
		return
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("%s: Content-Type = %q; se esperaba application/json", descripcion, ct)
	}
	if destino != nil {
		if err := json.Unmarshal(rec.Body.Bytes(), destino); err != nil {
			t.Errorf("%s: la respuesta no es JSON válido: %q", descripcion, rec.Body.String())
		}
	}
}

func servidorPrueba(t *testing.T) (http.Handler, *sql.DB) {
	a, db := almacenConDatos(t)
	return NuevoServidor(a).Rutas(), db
}

func TestP15_APICuentas(t *testing.T) {
	h, _ := servidorPrueba(t)
	var c Cuenta
	esperar(t, pedir(h, "GET", "/cuentas/1001", ""), "GET /cuentas/1001", 200, &c)
	if c != (Cuenta{"1001", "ANA", 10000}) {
		t.Errorf("GET /cuentas/1001 = %+v", c)
	}
	var e RespuestaError
	esperar(t, pedir(h, "GET", "/cuentas/9999", ""), "GET /cuentas/9999", 404, &e)
	if e.Error != "la cuenta no existe" {
		t.Errorf("mensaje de error = %q; se esperaba \"la cuenta no existe\"", e.Error)
	}
	c = Cuenta{}
	esperar(t, pedir(h, "POST", "/cuentas", `{"numero":"3001","titular":"NUEVA","saldo":50}`), "POST /cuentas", 201, &c)
	if c != (Cuenta{"3001", "NUEVA", 50}) {
		t.Errorf("POST /cuentas devolvió %+v", c)
	}
	esperar(t, pedir(h, "POST", "/cuentas", `{"numero":"3001","titular":"OTRA","saldo":0}`), "POST /cuentas duplicada", 409, nil)
	esperar(t, pedir(h, "POST", "/cuentas", `{"numero":"3002","titular":"","saldo":0}`), "POST /cuentas sin titular", 400, nil)
	esperar(t, pedir(h, "POST", "/cuentas", `{numero:3003}`), "POST /cuentas con JSON inválido", 400, nil)
	if rec := pedir(h, "DELETE", "/cuentas/1001", ""); rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("DELETE /cuentas/1001: código %d; se esperaba 405", rec.Code)
	}
}

func TestP20_APIMovimientos(t *testing.T) {
	h, db := servidorPrueba(t)
	var c Cuenta
	esperar(t, pedir(h, "POST", "/cuentas/1002/movimientos", `{"tipo":"D","importe":900,"descripcion":"SUELDO"}`),
		"depósito", 201, &c)
	if c.Saldo != 900 {
		t.Errorf("después del depósito saldo = %d; se esperaba 900", c.Saldo)
	}
	esperar(t, pedir(h, "POST", "/cuentas/1002/movimientos", `{"tipo":"E","importe":300}`), "extracción", 201, &c)
	if c.Saldo != 600 {
		t.Errorf("después de la extracción saldo = %d; se esperaba 600", c.Saldo)
	}
	casos := []struct {
		ruta, cuerpo string
		status       int
	}{
		{"/cuentas/1002/movimientos", `{"tipo":"E","importe":601}`, 422},
		{"/cuentas/1002/movimientos", `{"tipo":"Z","importe":1}`, 400},
		{"/cuentas/1002/movimientos", `{"tipo":"D","importe":0}`, 400},
		{"/cuentas/1002/movimientos", `no json`, 400},
		{"/cuentas/9999/movimientos", `{"tipo":"D","importe":1}`, 404},
	}
	for _, c := range casos {
		esperar(t, pedir(h, "POST", c.ruta, c.cuerpo), "POST "+c.ruta+" "+c.cuerpo, c.status, nil)
	}
	if s := saldoDB(t, db, "1002"); s != 600 {
		t.Errorf("los pedidos rechazados modificaron el saldo: %d", s)
	}

	var movs []Movimiento
	esperar(t, pedir(h, "GET", "/cuentas/1002/movimientos", ""), "GET movimientos", 200, &movs)
	want := []Movimiento{{1, "D", 900, "SUELDO"}, {2, "E", -300, ""}}
	if !slices.Equal(movs, want) {
		t.Errorf("GET /cuentas/1002/movimientos = %+v; se esperaba %+v", movs, want)
	}
	rec := pedir(h, "GET", "/cuentas/1001/movimientos", "")
	esperar(t, rec, "GET movimientos sin movimientos", 200, nil)
	if strings.TrimSpace(rec.Body.String()) != "[]" {
		t.Errorf("sin movimientos se esperaba [] y se obtuvo %q", rec.Body.String())
	}
	esperar(t, pedir(h, "GET", "/cuentas/9999/movimientos", ""), "GET movimientos de inexistente", 404, nil)
}

func TestP05_APIErrorInterno(t *testing.T) {
	h, db := servidorPrueba(t)
	db.Close() // simulamos que se cayó la base
	var e RespuestaError
	esperar(t, pedir(h, "GET", "/cuentas/1001", ""), "GET con la base caída", 500, &e)
	if e.Error != "error interno" {
		t.Errorf("mensaje = %q; se esperaba \"error interno\" (no muestres el detalle)", e.Error)
	}
}

// ---------- Parte C: mutantes ----------

type grabador struct{ n int }

func (g *grabador) Errorf(string, ...any) { g.n++ }

func validarMut(tipoMinuscula, tipoCualquiera, ceroValido, negativoValido, topeExclusivo, sinTope, cuentaBytes, permite31 bool) func(PedidoMovimiento) error {
	return func(p PedidoMovimiento) error {
		tipo := p.Tipo
		if tipoMinuscula {
			tipo = strings.ToUpper(tipo)
		}
		if !tipoCualquiera && tipo != "D" && tipo != "E" {
			return ErrDatosInvalidos
		}
		switch {
		case p.Importe == 0 && !ceroValido:
			return ErrDatosInvalidos
		case p.Importe < 0 && !negativoValido:
			return ErrDatosInvalidos
		case topeExclusivo && p.Importe >= TopeMovimiento:
			return ErrDatosInvalidos
		case !sinTope && p.Importe > TopeMovimiento:
			return ErrDatosInvalidos
		}
		largo := utf8.RuneCountInString(p.Descripcion)
		if cuentaBytes {
			largo = len(p.Descripcion)
		}
		limite := 30
		if permite31 {
			limite = 31
		}
		if largo > limite {
			return ErrDatosInvalidos
		}
		return nil
	}
}

func TestP15_VerificarValidarMovimiento(t *testing.T) {
	g := &grabador{}
	VerificarValidarMovimiento(g, ValidarMovimiento)
	if g.n > 0 {
		t.Fatalf("tu verificación reporta %d error(es) con la función CORRECTA: revisá tus casos esperados", g.n)
	}
	mutantes := []struct {
		pista string
		f     func(PedidoMovimiento) error
	}{
		{"acepta el tipo en minúsculas", validarMut(true, false, false, false, false, false, false, false)},
		{"acepta cualquier tipo", validarMut(false, true, false, false, false, false, false, false)},
		{"acepta importe 0", validarMut(false, false, true, false, false, false, false, false)},
		{"acepta importes negativos", validarMut(false, false, false, true, false, false, false, false)},
		{"rechaza el importe exactamente igual al tope", validarMut(false, false, false, false, true, false, false, false)},
		{"no controla el tope", validarMut(false, false, false, false, false, true, false, false)},
		{"cuenta bytes en vez de caracteres en la descripción (probá con Ñ o tildes)", validarMut(false, false, false, false, false, false, true, false)},
		{"acepta descripciones de 31 caracteres", validarMut(false, false, false, false, false, false, false, true)},
		{"no valida nada", func(PedidoMovimiento) error { return nil }},
		{"rechaza todo", func(PedidoMovimiento) error { return ErrDatosInvalidos }},
	}
	for _, m := range mutantes {
		g := &grabador{}
		func() {
			defer func() { recover() }()
			VerificarValidarMovimiento(g, m.f)
		}()
		if g.n == 0 {
			t.Errorf("mutante NO detectado: %s", m.pista)
		}
	}
}
