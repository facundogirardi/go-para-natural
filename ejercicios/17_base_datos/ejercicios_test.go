package basedatos

import (
	"errors"
	"path/filepath"
	"slices"
	"testing"
)

// nuevaBase crea una base vacía en una carpeta temporal, con las tablas creadas
// directamente (así los demás tests no dependen de que CrearTablas ande).
func nuevaBase(t *testing.T) *Repositorio {
	t.Helper()
	db, err := AbrirBase(filepath.Join(t.TempDir(), "prueba.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if _, err := db.Exec(Esquema); err != nil {
		t.Fatal(err)
	}
	return NuevoRepositorio(db)
}

func cargarCuentas(t *testing.T, r *Repositorio) {
	t.Helper()
	for _, c := range []Cuenta{
		{"1001", "ANA", "001", 10000},
		{"1003", "BETO", "001", 0},
		{"1002", "CARLA", "001", 5000},
		{"2001", "DANI", "002", 700},
	} {
		if _, err := r.db.Exec("INSERT INTO cuentas VALUES (?, ?, ?, ?)", c.Numero, c.Titular, c.Sucursal, c.Saldo); err != nil {
			t.Fatal(err)
		}
	}
}

func saldo(t *testing.T, r *Repositorio, numero string) int64 {
	t.Helper()
	var s int64
	if err := r.db.QueryRow("SELECT saldo FROM cuentas WHERE numero = ?", numero).Scan(&s); err != nil {
		t.Fatalf("no se pudo leer el saldo de %s: %v", numero, err)
	}
	return s
}

func cantidadMovimientos(t *testing.T, r *Repositorio) int {
	t.Helper()
	var n int
	r.db.QueryRow("SELECT COUNT(*) FROM movimientos").Scan(&n)
	return n
}

func TestCrearTablas(t *testing.T) {
	db, err := AbrirBase(filepath.Join(t.TempDir(), "vacia.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	r := NuevoRepositorio(db)
	if err := r.CrearTablas(); err != nil {
		t.Fatalf("CrearTablas devolvió error: %v", err)
	}
	if err := r.CrearTablas(); err != nil {
		t.Fatalf("CrearTablas por segunda vez devolvió error (usá IF NOT EXISTS): %v", err)
	}
	var n int
	db.QueryRow("SELECT COUNT(*) FROM sqlite_master WHERE type IN ('table','index') AND name IN ('cuentas','movimientos','idx_cuentas_sucursal')").Scan(&n)
	if n != 3 {
		t.Errorf("se encontraron %d de los 3 objetos esperados (cuentas, movimientos, idx_cuentas_sucursal)", n)
	}
}

func TestAltaYBuscar(t *testing.T) {
	r := nuevaBase(t)
	c := Cuenta{"5001", "ÑANDÚ SRL", "005", 12345}
	if err := r.Alta(c); err != nil {
		t.Fatalf("Alta devolvió error: %v", err)
	}
	got, err := r.Buscar("5001")
	if err != nil || got != c {
		t.Errorf("Buscar(5001) = (%+v, %v); se esperaba (%+v, nil)", got, err, c)
	}
	if err := r.Alta(Cuenta{"5001", "OTRO", "001", 0}); !errors.Is(err, ErrCuentaExistente) {
		t.Errorf("Alta duplicada: error = %v; se esperaba ErrCuentaExistente", err)
	}
	if err := r.Alta(Cuenta{"5002", "NEG", "001", -1}); !errors.Is(err, ErrImporteInvalido) {
		t.Errorf("Alta con saldo negativo: error = %v; se esperaba ErrImporteInvalido", err)
	}
	if got, err := r.Buscar("9999"); !errors.Is(err, ErrCuentaInexistente) || got != (Cuenta{}) {
		t.Errorf("Buscar(9999) = (%+v, %v); se esperaba (Cuenta{}, ErrCuentaInexistente)", got, err)
	}
	// Protección contra SQL injection: el número viaja como parámetro.
	if _, err := r.Buscar("' OR '1'='1"); !errors.Is(err, ErrCuentaInexistente) {
		t.Errorf("Buscar con comillas: error = %v; se esperaba ErrCuentaInexistente (¿concatenaste el SQL?)", err)
	}
}

func TestListarPorSucursal(t *testing.T) {
	r := nuevaBase(t)
	cargarCuentas(t, r)
	got, err := r.ListarPorSucursal("001")
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	var nums []string
	for _, c := range got {
		nums = append(nums, c.Numero)
	}
	if !slices.Equal(nums, []string{"1001", "1002", "1003"}) {
		t.Fatalf("ListarPorSucursal(001) = %v; se esperaba [1001 1002 1003] (ordenado)", nums)
	}
	if got[1] != (Cuenta{"1002", "CARLA", "001", 5000}) {
		t.Errorf("segunda cuenta = %+v", got[1])
	}
	vacia, err := r.ListarPorSucursal("999")
	if err != nil || vacia == nil || len(vacia) != 0 {
		t.Errorf("ListarPorSucursal(999) = (%#v, %v); se esperaba un slice vacío (no nil)", vacia, err)
	}
}

func TestDepositar(t *testing.T) {
	r := nuevaBase(t)
	cargarCuentas(t, r)
	if err := r.Depositar("1003", 250); err != nil {
		t.Fatalf("Depositar devolvió error: %v", err)
	}
	if s := saldo(t, r, "1003"); s != 250 {
		t.Errorf("saldo = %d; se esperaba 250", s)
	}
	if err := r.Depositar("1003", 0); !errors.Is(err, ErrImporteInvalido) {
		t.Errorf("Depositar 0: error = %v; se esperaba ErrImporteInvalido", err)
	}
	if err := r.Depositar("9999", 10); !errors.Is(err, ErrCuentaInexistente) {
		t.Errorf("Depositar en inexistente: error = %v; se esperaba ErrCuentaInexistente", err)
	}
	if n := cantidadMovimientos(t, r); n != 1 {
		t.Errorf("hay %d movimientos; se esperaba 1 (los fallidos no deben grabar movimiento)", n)
	}
}

func TestTransferir(t *testing.T) {
	r := nuevaBase(t)
	cargarCuentas(t, r)
	if err := r.Transferir("1001", "2001", 3000); err != nil {
		t.Fatalf("Transferir devolvió error: %v", err)
	}
	if s1, s2 := saldo(t, r, "1001"), saldo(t, r, "2001"); s1 != 7000 || s2 != 3700 {
		t.Errorf("saldos después de transferir = %d y %d; se esperaba 7000 y 3700", s1, s2)
	}
	fallos := []struct {
		origen, destino string
		importe         int64
		want            error
	}{
		{"1002", "1001", 999999, ErrSaldoInsuficiente},
		{"1001", "9999", 1, ErrCuentaInexistente},
		{"9999", "1001", 1, ErrCuentaInexistente},
		{"1001", "1002", -5, ErrImporteInvalido},
	}
	for _, f := range fallos {
		if err := r.Transferir(f.origen, f.destino, f.importe); !errors.Is(err, f.want) {
			t.Errorf("Transferir(%s, %s, %d): error = %v; se esperaba %v", f.origen, f.destino, f.importe, err, f.want)
		}
	}
	// Nada cambió por los fallos (ROLLBACK).
	if s1, s2, s3 := saldo(t, r, "1001"), saldo(t, r, "2001"), saldo(t, r, "1002"); s1 != 7000 || s2 != 3700 || s3 != 5000 {
		t.Errorf("después de los fallos los saldos son %d, %d, %d; se esperaba 7000, 3700, 5000", s1, s2, s3)
	}
	if n := cantidadMovimientos(t, r); n != 2 {
		t.Errorf("hay %d movimientos; se esperaban 2 (uno por cada cuenta de la transferencia OK)", n)
	}
}

func TestMovimientos(t *testing.T) {
	r := nuevaBase(t)
	cargarCuentas(t, r)
	r.db.Exec("INSERT INTO movimientos (numero, tipo, importe) VALUES ('1001','DEP',100),('2001','DEP',5),('1001','TRF',-40)")
	got, err := r.Movimientos("1001")
	want := []Movimiento{{1, "1001", "DEP", 100}, {3, "1001", "TRF", -40}}
	if err != nil || !slices.Equal(got, want) {
		t.Errorf("Movimientos(1001) = (%+v, %v); se esperaba %+v", got, err, want)
	}
	if got, err := r.Movimientos("1003"); err != nil || len(got) != 0 {
		t.Errorf("Movimientos(1003) = (%+v, %v); se esperaba vacío", got, err)
	}
}

func TestTotalesPorSucursal(t *testing.T) {
	r := nuevaBase(t)
	cargarCuentas(t, r)
	got, err := r.TotalesPorSucursal()
	want := []TotalSucursal{{"001", 3, 15000}, {"002", 1, 700}}
	if err != nil || !slices.Equal(got, want) {
		t.Errorf("TotalesPorSucursal = (%+v, %v); se esperaba %+v", got, err, want)
	}
}

func TestBaja(t *testing.T) {
	r := nuevaBase(t)
	cargarCuentas(t, r)
	if err := r.Baja("1003"); err != nil {
		t.Errorf("Baja(1003) devolvió error: %v", err)
	}
	if _, err := r.Buscar("1003"); !errors.Is(err, ErrCuentaInexistente) {
		t.Errorf("después de la baja, Buscar(1003) error = %v; se esperaba ErrCuentaInexistente", err)
	}
	if err := r.Baja("1003"); !errors.Is(err, ErrCuentaInexistente) {
		t.Errorf("Baja de inexistente: error = %v; se esperaba ErrCuentaInexistente", err)
	}
	if err := r.Baja("1001"); !errors.Is(err, ErrImporteInvalido) {
		t.Errorf("Baja con saldo: error = %v; se esperaba ErrImporteInvalido", err)
	}
}
