package cortecontrol

import (
	"errors"
	"reflect"
	"slices"
	"testing"
)

var movimientos = []Movimiento{
	{"001", "1001", 100000},
	{"001", "1001", 50000},
	{"001", "1002", 20000},
	{"002", "2001", -5000},
	{"003", "1001", 123456789},
	{"003", "3005", 1},
	{"003", "3005", 2},
	{"003", "3005", 3},
}

var reporteEsperado = Reporte{
	Sucursales: []TotalSucursal{
		{"001", []TotalCuenta{{"1001", 2, 150000}, {"1002", 1, 20000}}, 170000},
		{"002", []TotalCuenta{{"2001", 1, -5000}}, -5000},
		{"003", []TotalCuenta{{"1001", 1, 123456789}, {"3005", 3, 6}}, 123456795},
	},
	TotalGeneral: 123621795,
}

func TestCorteControl(t *testing.T) {
	got, err := CorteControl(movimientos)
	if err != nil {
		t.Fatalf("CorteControl devolvió error: %v", err)
	}
	if !reflect.DeepEqual(got, reporteEsperado) {
		t.Errorf("CorteControl =\n  %+v\nse esperaba\n  %+v", got, reporteEsperado)
	}
}

func TestCorteControlUnSoloRegistroYVacio(t *testing.T) {
	got, err := CorteControl([]Movimiento{{"009", "X", 700}})
	want := Reporte{Sucursales: []TotalSucursal{{"009", []TotalCuenta{{"X", 1, 700}}, 700}}, TotalGeneral: 700}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("CorteControl(1 registro) = (%+v, %v); se esperaba (%+v, nil)", got, err, want)
	}

	got, err = CorteControl(nil)
	if err != nil || !reflect.DeepEqual(got, Reporte{}) {
		t.Errorf("CorteControl(nil) = (%+v, %v); se esperaba (Reporte{}, nil)", got, err)
	}
}

func TestCorteControlFueraDeSecuencia(t *testing.T) {
	casos := [][]Movimiento{
		{{"002", "1", 1}, {"001", "1", 1}},
		{{"001", "2", 1}, {"001", "1", 1}},
		{{"001", "1", 1}, {"002", "5", 1}, {"002", "4", 1}},
	}
	for _, movs := range casos {
		got, err := CorteControl(movs)
		if !errors.Is(err, ErrFueraDeSecuencia) {
			t.Errorf("CorteControl(%v) error = %v; se esperaba ErrFueraDeSecuencia", movs, err)
		}
		if !reflect.DeepEqual(got, Reporte{}) {
			t.Errorf("con error se esperaba Reporte{} vacío")
		}
	}
}

func TestImprimirReporte(t *testing.T) {
	want := "" +
		"SUCURSAL 001\n" +
		"  CUENTA 1001     MOVS   2 TOTAL       1.500,00\n" +
		"  CUENTA 1002     MOVS   1 TOTAL         200,00\n" +
		"  TOTAL SUCURSAL 001       1.700,00\n" +
		"SUCURSAL 002\n" +
		"  CUENTA 2001     MOVS   1 TOTAL         -50,00\n" +
		"  TOTAL SUCURSAL 002         -50,00\n" +
		"SUCURSAL 003\n" +
		"  CUENTA 1001     MOVS   1 TOTAL   1.234.567,89\n" +
		"  CUENTA 3005     MOVS   3 TOTAL           0,06\n" +
		"  TOTAL SUCURSAL 003   1.234.567,95\n" +
		"TOTAL GENERAL   1.236.217,95\n"
	if got := ImprimirReporte(reporteEsperado); got != want {
		t.Errorf("ImprimirReporte =\n%s\nse esperaba\n%s", got, want)
	}
	if got := ImprimirReporte(Reporte{}); got != "TOTAL GENERAL           0,00\n" {
		t.Errorf("ImprimirReporte(vacío) = %q", got)
	}
}

func TestAparear(t *testing.T) {
	maestro := []RegMaestro{{"A01", 100}, {"A03", 300}, {"A05", 500}, {"A07", 700}, {"A09", 900}}
	novedades := []Novedad{
		{"A00", 'A', 1},  // alta antes del primero
		{"A02", 'B', 0},  // baja inexistente
		{"A03", 'M', 33}, // modificación
		{"A04", 'A', 44}, // alta en el medio
		{"A05", 'B', 0},  // baja
		{"A07", 'A', 77}, // alta existente
		{"A08", 'M', 88}, // modificación inexistente
		{"A09", 'X', 0},  // tipo inválido
		{"A10", 'A', 10}, // alta después del último
	}
	got, errs := Aparear(maestro, novedades)
	want := []RegMaestro{{"A00", 1}, {"A01", 100}, {"A03", 33}, {"A04", 44}, {"A07", 700}, {"A09", 900}, {"A10", 10}}
	if !slices.Equal(got, want) {
		t.Errorf("Aparear maestro =\n  %v\nse esperaba\n  %v", got, want)
	}
	wantErrs := []string{"BAJA INEXISTENTE A02", "ALTA EXISTENTE A07", "MODIFICACION INEXISTENTE A08", "TIPO INVALIDO A09"}
	if !slices.Equal(errs, wantErrs) {
		t.Errorf("Aparear errores =\n  %q\nse esperaba\n  %q", errs, wantErrs)
	}
}

func TestAparearCasosBorde(t *testing.T) {
	m := []RegMaestro{{"X", 1}, {"Y", 2}}
	got, errs := Aparear(m, nil)
	if !slices.Equal(got, m) || len(errs) != 0 {
		t.Errorf("Aparear sin novedades = (%v, %v); se esperaba (%v, [])", got, errs, m)
	}
	got, errs = Aparear(nil, []Novedad{{"K", 'A', 5}, {"L", 'B', 0}})
	if !slices.Equal(got, []RegMaestro{{"K", 5}}) || !slices.Equal(errs, []string{"BAJA INEXISTENTE L"}) {
		t.Errorf("Aparear sin maestro = (%v, %q)", got, errs)
	}
}
