package mapas

import (
	"maps"
	"slices"
	"testing"
)

var ventasDePrueba = []Venta{
	{"CENTRO", "YERBA", 1000},
	{"NORTE", "AZUCAR", 500},
	{"CENTRO", "AZUCAR", 700},
	{"SUR", "YERBA", 300},
	{"NORTE", "CAFE", 1500},
	{"CENTRO", "YERBA", 200},
}

func TestDescripcionProvincia(t *testing.T) {
	if d, ok := DescripcionProvincia("X"); d != "CORDOBA" || !ok {
		t.Errorf("DescripcionProvincia(\"X\") = (%q, %v); se esperaba (\"CORDOBA\", true)", d, ok)
	}
	if d, ok := DescripcionProvincia("Z"); d != "CODIGO INEXISTENTE" || ok {
		t.Errorf("DescripcionProvincia(\"Z\") = (%q, %v); se esperaba (\"CODIGO INEXISTENTE\", false)", d, ok)
	}
}

func TestTotalPorSucursal(t *testing.T) {
	want := map[string]int64{"CENTRO": 1900, "NORTE": 2000, "SUR": 300}
	if got := TotalPorSucursal(ventasDePrueba); !maps.Equal(got, want) {
		t.Errorf("TotalPorSucursal = %v; se esperaba %v", got, want)
	}
	got := TotalPorSucursal(nil)
	if got == nil || len(got) != 0 {
		t.Errorf("TotalPorSucursal(nil) = %#v; se esperaba un map vacío (no nil)", got)
	}
}

func TestClavesOrdenadas(t *testing.T) {
	m := map[string]int64{"SUR": 1, "CENTRO": 2, "NORTE": 3, "ESTE": 4}
	want := []string{"CENTRO", "ESTE", "NORTE", "SUR"}
	// Se repite varias veces porque el orden de un map es aleatorio.
	for range 20 {
		if got := ClavesOrdenadas(m); !slices.Equal(got, want) {
			t.Fatalf("ClavesOrdenadas = %v; se esperaba %v", got, want)
		}
	}
}

func TestProductoMasVendido(t *testing.T) {
	if p, ok := ProductoMasVendido(ventasDePrueba); p != "CAFE" || !ok {
		t.Errorf("ProductoMasVendido = (%q, %v); se esperaba (\"CAFE\", true)", p, ok)
	}
	empate := []Venta{{"A", "ZAPATO", 100}, {"A", "MEDIA", 60}, {"B", "MEDIA", 40}, {"A", "ANTEOJO", 10}}
	for range 20 {
		if p, _ := ProductoMasVendido(empate); p != "MEDIA" {
			t.Fatalf("ProductoMasVendido con empate = %q; se esperaba \"MEDIA\" (alfabéticamente primero)", p)
		}
	}
	if p, ok := ProductoMasVendido(nil); p != "" || ok {
		t.Errorf("ProductoMasVendido(nil) = (%q, %v); se esperaba (\"\", false)", p, ok)
	}
}

func TestContarPalabras(t *testing.T) {
	got := ContarPalabras("Hola mundo. HOLA, Natural! hola go ... ?")
	want := map[string]int{"hola": 3, "mundo": 1, "natural": 1, "go": 1}
	if !maps.Equal(got, want) {
		t.Errorf("ContarPalabras = %v; se esperaba %v", got, want)
	}
}

func TestUnicos(t *testing.T) {
	got := Unicos([]string{"B", "A", "B", "C", "A"})
	if !slices.Equal(got, []string{"B", "A", "C"}) {
		t.Errorf("Unicos = %v; se esperaba [B A C]", got)
	}
	if got := Unicos(nil); len(got) != 0 {
		t.Errorf("Unicos(nil) = %v; se esperaba vacío", got)
	}
}

func TestInvertirMapa(t *testing.T) {
	m := map[string]string{"AR": "ARGENTINA", "UY": "URUGUAY"}
	want := map[string]string{"ARGENTINA": "AR", "URUGUAY": "UY"}
	if got := InvertirMapa(m); !maps.Equal(got, want) {
		t.Errorf("InvertirMapa = %v; se esperaba %v", got, want)
	}
}

func TestAgruparPorSucursal(t *testing.T) {
	got := AgruparPorSucursal(ventasDePrueba)
	want := map[string][]string{
		"CENTRO": {"YERBA", "AZUCAR", "YERBA"},
		"NORTE":  {"AZUCAR", "CAFE"},
		"SUR":    {"YERBA"},
	}
	if !maps.EqualFunc(got, want, slices.Equal) {
		t.Errorf("AgruparPorSucursal = %v; se esperaba %v", got, want)
	}
}
