package migracion

import (
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func nuevaBase(t *testing.T) *sql.DB {
	t.Helper()
	db, err := AbrirBase(filepath.Join(t.TempDir(), "prueba.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func abrir(t *testing.T, ruta string) *os.File {
	t.Helper()
	f, err := os.Open(ruta)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { f.Close() })
	return f
}

// baseCargada crea la base con el maestro de prueba cargado directamente por SQL.
func baseCargada(t *testing.T) *sql.DB {
	t.Helper()
	db := nuevaBase(t)
	if _, err := db.Exec(Esquema); err != nil {
		t.Fatal(err)
	}
	_, err := db.Exec(`INSERT INTO cuentas VALUES
		('00001001','ANA PEREZ','001',150000), ('00001002','BETO GOMEZ','001',0),
		('00001003','CARLA DIAZ','002',-5000), ('00001004','DANI LOPEZ','002',12345678),
		('00001007','FABIANA SOSA','003',99999)`)
	if err != nil {
		t.Fatal(err)
	}
	return db
}

func saldos(t *testing.T, db *sql.DB) map[string]int64 {
	t.Helper()
	rows, err := db.Query("SELECT numero, saldo FROM cuentas")
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	m := map[string]int64{}
	for rows.Next() {
		var n string
		var s int64
		rows.Scan(&n, &s)
		m[n] = s
	}
	return m
}

func TestP10_ParsearCuenta(t *testing.T) {
	got, err := ParsearCuenta("00001003CARLA DIAZ          002-00000005000")
	want := Cuenta{"00001003", "CARLA DIAZ", "002", -5000}
	if err != nil || got != want {
		t.Errorf("ParsearCuenta = (%+v, %v); se esperaba (%+v, nil)", got, err, want)
	}
	got, err = ParsearCuenta("A1      X                   9  +99999999999")
	want = Cuenta{"A1", "X", "9", 99999999999}
	if err != nil || got != want {
		t.Errorf("ParsearCuenta = (%+v, %v); se esperaba (%+v, nil)", got, err, want)
	}
	malos := []string{
		"",
		"00001003CARLA DIAZ          002-00000005000 ",
		"        CARLA DIAZ          002-00000005000",
		"00001003                    002-00000005000",
		"00001003CARLA DIAZ             -00000005000",
		"00001003CARLA DIAZ          002*00000005000",
		"00001003CARLA DIAZ          002-0000000500X",
	}
	for _, l := range malos {
		if got, err := ParsearCuenta(l); !errors.Is(err, ErrRegistroInvalido) || got != (Cuenta{}) {
			t.Errorf("ParsearCuenta(%q) = (%+v, %v); se esperaba ErrRegistroInvalido", l, got, err)
		}
	}
}

func TestP20_CargarMaestro(t *testing.T) {
	db := nuevaBase(t)
	carga, err := CargarMaestro(db, abrir(t, "testdata/maestro.dat"))
	if err != nil {
		t.Fatalf("CargarMaestro devolvió error: %v", err)
	}
	if carga.Cargados != 5 || !slices.Equal(carga.Rechazados, []int{6, 7, 8, 10}) {
		t.Errorf("Carga = %+v; se esperaba Cargados 5 y Rechazados [6 7 8 10]", carga)
	}
	want := map[string]int64{"00001001": 150000, "00001002": 0, "00001003": -5000, "00001004": 12345678, "00001007": 99999}
	if got := saldos(t, db); fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("cuentas en la base = %v; se esperaba %v", got, want)
	}
	var titular string
	db.QueryRow("SELECT titular FROM cuentas WHERE numero = '00001002'").Scan(&titular)
	if titular != "BETO GOMEZ" {
		t.Errorf("titular de 00001002 = %q; se esperaba \"BETO GOMEZ\" (la repetida no debe pisarla)", titular)
	}
	// Segunda carga del mismo archivo: todas ya existen.
	carga, err = CargarMaestro(db, abrir(t, "testdata/maestro.dat"))
	if err != nil || carga.Cargados != 0 || len(carga.Rechazados) != 9 {
		t.Errorf("segunda carga = (%+v, %v); se esperaba 0 cargados y 9 rechazados", carga, err)
	}
}

func TestP15_AplicarNovedades(t *testing.T) {
	db := baseCargada(t)
	ap, err := AplicarNovedades(db, abrir(t, "testdata/novedades.csv"))
	if err != nil {
		t.Fatalf("AplicarNovedades devolvió error: %v", err)
	}
	if ap.Aplicadas != 5 {
		t.Errorf("Aplicadas = %d; se esperaba 5", ap.Aplicadas)
	}
	want := map[string]int64{"00001001": 140000, "00001002": 0, "00001003": 0, "00001004": 2345678, "00001007": 0}
	if got := saldos(t, db); fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("saldos = %v; se esperaba %v", got, want)
	}
	rows, err := db.Query("SELECT numero, tipo, importe FROM movimientos ORDER BY id")
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var movs []string
	for rows.Next() {
		var n, tp string
		var imp int64
		rows.Scan(&n, &tp, &imp)
		movs = append(movs, fmt.Sprintf("%s %s %d", n, tp, imp))
	}
	wantMovs := []string{"00001001 D 50000", "00001003 D 5000", "00001004 E -10000000", "00001007 E -99999", "00001001 E -60000"}
	if !slices.Equal(movs, wantMovs) {
		t.Errorf("movimientos =\n  %q\nse esperaba\n  %q", movs, wantMovs)
	}
}

func TestP15_NovedadesRechazadas(t *testing.T) {
	db := baseCargada(t)
	ap, err := AplicarNovedades(db, abrir(t, "testdata/novedades.csv"))
	if err != nil {
		t.Fatalf("AplicarNovedades devolvió error: %v", err)
	}
	want := []Rechazo{
		{3, ErrSaldoInsuficiente}, {6, ErrCuentaInexistente}, {8, ErrRegistroInvalido},
		{9, ErrRegistroInvalido}, {10, ErrRegistroInvalido}, {13, ErrRegistroInvalido},
	}
	if len(ap.Rechazos) != len(want) {
		t.Fatalf("Rechazos = %+v; se esperaban %d", ap.Rechazos, len(want))
	}
	for i, w := range want {
		if ap.Rechazos[i].Linea != w.Linea || !errors.Is(ap.Rechazos[i].Err, w.Err) {
			t.Errorf("rechazo %d = {%d %v}; se esperaba {%d %v}", i, ap.Rechazos[i].Linea, ap.Rechazos[i].Err, w.Linea, w.Err)
		}
	}
}

func reporteEsperado(filas [][3]any, totCant int, totSaldo int64) string {
	var b strings.Builder
	b.WriteString("REPORTE DE SALDOS POR SUCURSAL\n")
	fmt.Fprintf(&b, "%-4s %7s %16s\n", "SUC", "CUENTAS", "SALDO")
	for _, f := range filas {
		fmt.Fprintf(&b, "%-4s %7d %16s\n", f[0], f[1], Importe(f[2].(int64)))
	}
	fmt.Fprintf(&b, "%-4s %7d %16s\n", "TOT", totCant, Importe(totSaldo))
	return b.String()
}

func TestP20_GenerarReporte(t *testing.T) {
	db := baseCargada(t)
	var sb strings.Builder
	if err := GenerarReporte(db, &sb); err != nil {
		t.Fatalf("GenerarReporte devolvió error: %v", err)
	}
	want := reporteEsperado([][3]any{
		{"001", 2, int64(150000)}, {"002", 2, int64(12340678)}, {"003", 1, int64(99999)},
	}, 5, 12590677)
	if sb.String() != want {
		t.Errorf("reporte =\n%s\nse esperaba\n%s", sb.String(), want)
	}
}

func TestP20_Ejecutar(t *testing.T) {
	dir := t.TempDir()
	reporte := filepath.Join(dir, "reporte.txt")
	carga, ap, err := Ejecutar("testdata/maestro.dat", "testdata/novedades.csv", filepath.Join(dir, "base.db"), reporte)
	if err != nil {
		t.Fatalf("Ejecutar devolvió error: %v", err)
	}
	if carga.Cargados != 5 || ap.Aplicadas != 5 || len(ap.Rechazos) != 6 {
		t.Errorf("Ejecutar: Cargados=%d Aplicadas=%d Rechazos=%d; se esperaba 5, 5, 6", carga.Cargados, ap.Aplicadas, len(ap.Rechazos))
	}
	got, err := os.ReadFile(reporte)
	if err != nil {
		t.Fatalf("no se generó el reporte: %v", err)
	}
	want := reporteEsperado([][3]any{
		{"001", 2, int64(140000)}, {"002", 2, int64(2345678)}, {"003", 1, int64(0)},
	}, 5, 2485678)
	if string(got) != want {
		t.Errorf("reporte =\n%s\nse esperaba\n%s(¿te faltó el Flush?)", got, want)
	}
	_, _, err = Ejecutar(filepath.Join(dir, "no_existe.dat"), "testdata/novedades.csv", filepath.Join(dir, "b2.db"), reporte)
	if !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("maestro inexistente: error = %v; se esperaba uno que envuelva fs.ErrNotExist", err)
	}
}
