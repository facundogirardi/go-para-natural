package programa

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParsearParametros(t *testing.T) {
	validos := []struct {
		args []string
		want Parametros
	}{
		{[]string{"-entrada", "a.dat", "-salida", "b.csv"}, Parametros{"a.dat", "b.csv", "csv", false}},
		{[]string{"-salida=b.json", "-entrada=a.dat", "-formato", "json", "-solo-activos"}, Parametros{"a.dat", "b.json", "json", true}},
		{[]string{"--entrada", "a", "--salida", "b", "--formato=csv"}, Parametros{"a", "b", "csv", false}},
	}
	for _, c := range validos {
		got, err := ParsearParametros(c.args)
		if err != nil || got != c.want {
			t.Errorf("ParsearParametros(%q) = (%+v, %v); se esperaba (%+v, nil)", c.args, got, err, c.want)
		}
	}
	invalidos := [][]string{
		{},
		{"-entrada", "a.dat"},
		{"-salida", "b.csv"},
		{"-entrada", "a", "-salida", "b", "-formato", "xml"},
		{"-entrada", "a", "-salida", "b", "-desconocido"},
		{"-entrada", "a", "-salida", "b", "sobrante"},
		{"-entrada"},
	}
	for _, args := range invalidos {
		got, err := ParsearParametros(args)
		if !errors.Is(err, ErrParametros) || got != (Parametros{}) {
			t.Errorf("ParsearParametros(%q) = (%+v, %v); se esperaba (Parametros{}, ErrParametros)", args, got, err)
		}
	}
}

const entradaPrueba = "000042JUAN PEREZ          +00000123450A\n" +
	"\n" +
	"000043MARIA GOMEZ         -00000005000B\n" +
	"BASURA\n" +
	"000044LUIS                +00000000001A\n"

func preparar(t *testing.T, contenido string) (dir, entrada string) {
	t.Helper()
	dir = t.TempDir()
	entrada = filepath.Join(dir, "clientes.dat")
	if err := os.WriteFile(entrada, []byte(contenido), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir, entrada
}

func correr(args ...string) (rc int, stdout, stderr string) {
	var out, errb strings.Builder
	rc = Ejecutar(args, &out, &errb)
	return rc, out.String(), errb.String()
}

func leer(t *testing.T, ruta string) string {
	t.Helper()
	b, err := os.ReadFile(ruta)
	if err != nil {
		t.Fatalf("no se generó %s: %v", ruta, err)
	}
	return string(b)
}

func TestEjecutarCSV(t *testing.T) {
	dir, entrada := preparar(t, entradaPrueba)
	salida := filepath.Join(dir, "salida.csv")
	rc, out, errs := correr("-entrada", entrada, "-salida", salida)
	if rc != RCAdvertencia {
		t.Errorf("RC = %d; se esperaba %d (hubo un rechazado)", rc, RCAdvertencia)
	}
	if out != "LEIDOS 4 GRABADOS 3 RECHAZADOS 1\n" {
		t.Errorf("stdout = %q; se esperaba \"LEIDOS 4 GRABADOS 3 RECHAZADOS 1\\n\"", out)
	}
	if !strings.HasPrefix(errs, "RECHAZADO linea 4: ") {
		t.Errorf("stderr = %q; se esperaba que empiece con \"RECHAZADO linea 4: \"", errs)
	}
	want := "id;nombre;saldo;activo\n42;JUAN PEREZ;1234.50;S\n43;MARIA GOMEZ;-50.00;N\n44;LUIS;0.01;S\n"
	if got := leer(t, salida); got != want {
		t.Errorf("archivo CSV =\n%s\nse esperaba\n%s", got, want)
	}
}

func TestEjecutarJSONSoloActivos(t *testing.T) {
	dir, entrada := preparar(t, strings.ReplaceAll(entradaPrueba, "BASURA\n", ""))
	salida := filepath.Join(dir, "salida.json")
	rc, out, _ := correr("-entrada", entrada, "-salida", salida, "-formato", "json", "-solo-activos")
	if rc != RCOk {
		t.Errorf("RC = %d; se esperaba 0", rc)
	}
	if out != "LEIDOS 3 GRABADOS 2 RECHAZADOS 0\n" {
		t.Errorf("stdout = %q", out)
	}
	want := `[
  {
    "id": 42,
    "nombre": "JUAN PEREZ",
    "saldo_centavos": 123450,
    "activo": true
  },
  {
    "id": 44,
    "nombre": "LUIS",
    "saldo_centavos": 1,
    "activo": true
  }
]
`
	if got := leer(t, salida); got != want {
		t.Errorf("archivo JSON =\n%s\nse esperaba\n%s", got, want)
	}
}

func TestEjecutarArchivoVacioJSON(t *testing.T) {
	dir, entrada := preparar(t, "")
	salida := filepath.Join(dir, "vacio.json")
	if rc, out, _ := correr("-entrada", entrada, "-salida", salida, "-formato=json"); rc != RCOk || out != "LEIDOS 0 GRABADOS 0 RECHAZADOS 0\n" {
		t.Errorf("con entrada vacía: RC=%d stdout=%q", rc, out)
	}
	if got := leer(t, salida); got != "[]\n" {
		t.Errorf("JSON con entrada vacía = %q; se esperaba \"[]\\n\"", got)
	}
}

func TestEjecutarErrores(t *testing.T) {
	dir, entrada := preparar(t, entradaPrueba)
	rc, out, errs := correr("-entrada", entrada)
	if rc != RCParametros || !strings.HasPrefix(errs, "ERROR: ") || out != "" {
		t.Errorf("sin -salida: RC=%d stderr=%q stdout=%q; se esperaba RC 8 y \"ERROR: ...\" en stderr", rc, errs, out)
	}
	rc, _, errs = correr("-entrada", filepath.Join(dir, "no_existe.dat"), "-salida", filepath.Join(dir, "x.csv"))
	if rc != RCErrorArchivo || !strings.HasPrefix(errs, "ERROR: ") {
		t.Errorf("entrada inexistente: RC=%d stderr=%q; se esperaba RC 12", rc, errs)
	}
	rc, _, _ = correr("-entrada", entrada, "-salida", filepath.Join(dir, "carpeta_que_no_existe", "x.csv"))
	if rc != RCErrorArchivo {
		t.Errorf("salida imposible de crear: RC=%d; se esperaba 12", rc)
	}
}
