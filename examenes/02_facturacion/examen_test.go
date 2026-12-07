package facturacion

import (
	"errors"
	"maps"
	"slices"
	"strings"
	"testing"
)

func TestP10_ParsearImporte(t *testing.T) {
	validos := map[string]int64{"15000.50": 1500050, "1": 100, "0.01": 1, "99.9": 9990, "007.00": 700}
	for s, want := range validos {
		got, err := ParsearImporte(s)
		if err != nil || got != want {
			t.Errorf("ParsearImporte(%q) = (%d, %v); se esperaba (%d, nil)", s, got, err, want)
		}
	}
	for _, s := range []string{"", "0", "0.00", "-5", "+5", "1.234", "1,5", "abc", "1.", ".5", " 5"} {
		if _, err := ParsearImporte(s); !errors.Is(err, ErrImporteInvalido) {
			t.Errorf("ParsearImporte(%q) error = %v; se esperaba ErrImporteInvalido", s, err)
		}
	}
}

func TestP15_ParsearLineaValida(t *testing.T) {
	casos := []struct {
		linea string
		want  Factura
	}{
		{"A0001-00000123;ACME SA;20261105;15000.50", Factura{"A0001-00000123", "ACME SA", "20261105", 1500050}},
		{"  B0002-00000001 ; Kiosco Pepe ;20240229; 10 ", Factura{"B0002-00000001", "Kiosco Pepe", "20240229", 1000}},
		{"C9999-99999999;X;19991231;0.5", Factura{"C9999-99999999", "X", "19991231", 50}},
	}
	for _, c := range casos {
		got, err := ParsearLinea(c.linea)
		if err != nil || got != c.want {
			t.Errorf("ParsearLinea(%q) =\n  (%+v, %v)\nse esperaba\n  (%+v, nil)", c.linea, got, err, c.want)
		}
	}
}

func TestP20_ParsearLineaInvalida(t *testing.T) {
	casos := []struct {
		linea string
		want  error
	}{
		{"A0001-00000123;ACME;20261105", ErrCantidadCampos},
		{"A0001-00000123;ACME;20261105;10;EXTRA", ErrCantidadCampos},
		{"sin separadores", ErrCantidadCampos},
		{"D0001-00000123;ACME;20261105;10", ErrNumeroInvalido},
		{"A001-00000123;ACME;20261105;10", ErrNumeroInvalido},
		{"A0001/00000123;ACME;20261105;10", ErrNumeroInvalido},
		{"A0001-0000012X;ACME;20261105;10", ErrNumeroInvalido},
		{"a0001-00000123;ACME;20261105;10", ErrNumeroInvalido},
		{"A0001-00000123;   ;20261105;10", ErrClienteVacio},
		{"A0001-00000123;ACME;20261131;10", ErrFechaInvalida},
		{"A0001-00000123;ACME;20250229;10", ErrFechaInvalida},
		{"A0001-00000123;ACME;2026-11-05;10", ErrFechaInvalida},
		{"A0001-00000123;ACME;261105;10", ErrFechaInvalida},
		{"A0001-00000123;ACME;20261105;0", ErrImporteInvalido},
		{"A0001-00000123;ACME;20261105;-10", ErrImporteInvalido},
		{"A0001-00000123;ACME;20261105;10,50", ErrImporteInvalido},
		{"A0001-00000123;ACME;20261105;", ErrImporteInvalido},
	}
	for _, c := range casos {
		got, err := ParsearLinea(c.linea)
		if !errors.Is(err, c.want) {
			t.Errorf("ParsearLinea(%q) error = %v; se esperaba %v", c.linea, err, c.want)
		}
		if got != (Factura{}) {
			t.Errorf("ParsearLinea(%q) con error debe devolver Factura{} vacía", c.linea)
		}
	}
}

const archivo = `# Archivo de facturación noviembre/diciembre
A0001-00000001;ACME SA;20261105;1000.00
A0001-00000002;KIOSCO PEPE;20261110;250.50

B0001-00000001;ACME SA;20261201;500
LINEA BASURA
A0001-00000003;LA ESQUINA;20261215;0
   # comentario con espacios adelante
A0001-00000002;OTRO;20261220;99
C0001-00000009;KIOSCO PEPE;20261231;49.50
A0001-00000004;ACME SA;20261332;10
`

func TestP20_ProcesarArchivoTotales(t *testing.T) {
	res, err := ProcesarArchivo(strings.NewReader(archivo))
	if err != nil {
		t.Fatalf("ProcesarArchivo devolvió error: %v", err)
	}
	if res.Validas != 4 {
		t.Errorf("Validas = %d; se esperaba 4", res.Validas)
	}
	wantCli := map[string]int64{"ACME SA": 150000, "KIOSCO PEPE": 30000}
	if !maps.Equal(res.TotalPorCliente, wantCli) {
		t.Errorf("TotalPorCliente = %v; se esperaba %v", res.TotalPorCliente, wantCli)
	}
	wantMes := map[string]int64{"202611": 125050, "202612": 54950}
	if !maps.Equal(res.TotalPorMes, wantMes) {
		t.Errorf("TotalPorMes = %v; se esperaba %v", res.TotalPorMes, wantMes)
	}
	if res.TotalGeneral != 180000 {
		t.Errorf("TotalGeneral = %d; se esperaba 180000", res.TotalGeneral)
	}
	vacio, _ := ProcesarArchivo(strings.NewReader(""))
	if vacio.TotalPorCliente == nil || vacio.TotalPorMes == nil {
		t.Errorf("con archivo vacío los maps deben estar creados (no nil)")
	}
}

func TestP15_ProcesarArchivoRechazos(t *testing.T) {
	res, _ := ProcesarArchivo(strings.NewReader(archivo))
	var lineas []int
	for _, r := range res.Rechazos {
		lineas = append(lineas, r.Linea)
	}
	if !slices.Equal(lineas, []int{6, 7, 9, 11}) {
		t.Fatalf("líneas rechazadas = %v; se esperaba [6 7 9 11]", lineas)
	}
	wantErr := []error{ErrCantidadCampos, ErrImporteInvalido, ErrDuplicada, ErrFechaInvalida}
	for i, r := range res.Rechazos {
		if !errors.Is(r.Err, wantErr[i]) {
			t.Errorf("rechazo de la línea %d: error = %v; se esperaba %v", r.Linea, r.Err, wantErr[i])
		}
	}
}

func TestP10_Duplicadas(t *testing.T) {
	entrada := "A0001-00000001;X;20260101;1\n" +
		"A0001-00000001;Y;20260101;2\n" + // duplicada de una válida
		"A0001-00000002;Z;20260199;3\n" + // inválida (fecha)
		"A0001-00000002;Z;20260102;4\n" // NO es duplicada: la anterior fue rechazada
	res, _ := ProcesarArchivo(strings.NewReader(entrada))
	if res.Validas != 2 || len(res.Rechazos) != 2 {
		t.Fatalf("Validas=%d Rechazos=%d; se esperaba 2 y 2", res.Validas, len(res.Rechazos))
	}
	if !errors.Is(res.Rechazos[0].Err, ErrDuplicada) || res.Rechazos[0].Linea != 2 {
		t.Errorf("primer rechazo = %+v; se esperaba línea 2 con ErrDuplicada", res.Rechazos[0])
	}
	if res.TotalGeneral != 500 {
		t.Errorf("TotalGeneral = %d; se esperaba 500", res.TotalGeneral)
	}
}

func TestP10_TopClientes(t *testing.T) {
	tot := map[string]int64{"ACME": 500, "BETA": 900, "ZETA": 500, "ALFA": 100, "MEGA": 900}
	casos := []struct {
		n    int
		want []string
	}{
		{1, []string{"BETA"}},
		{3, []string{"BETA", "MEGA", "ACME"}},
		{10, []string{"BETA", "MEGA", "ACME", "ZETA", "ALFA"}},
	}
	for _, c := range casos {
		for range 10 { // el orden de los maps es aleatorio: repetimos
			if got := TopClientes(tot, c.n); !slices.Equal(got, c.want) {
				t.Fatalf("TopClientes(n=%d) = %v; se esperaba %v", c.n, got, c.want)
			}
		}
	}
	if got := TopClientes(map[string]int64{}, 3); len(got) != 0 {
		t.Errorf("TopClientes(vacío) = %v; se esperaba vacío", got)
	}
}
