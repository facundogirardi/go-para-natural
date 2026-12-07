package batch

import (
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// Sólo para instructores: regenera los archivos esperados de testdata a partir
// de la solución.  go test -tags solucion ./ejercicios/14_batch_completo/ -actualizar
var actualizar = flag.Bool("actualizar", false, "regenera los archivos esperados de testdata")

const (
	archivoEntrada    = "testdata/movimientos.dat"
	listadoEsperado   = "testdata/listado_esperado.txt"
	rechazosEsperados = "testdata/rechazos_esperado.txt"
	lineasPorPagina   = 15
)

// primeraDiferencia describe la primera línea en que got y want difieren.
func primeraDiferencia(got, want string) string {
	g := strings.Split(got, "\n")
	w := strings.Split(want, "\n")
	for i := 0; i < max(len(g), len(w)); i++ {
		var lg, lw string
		if i < len(g) {
			lg = g[i]
		}
		if i < len(w) {
			lw = w[i]
		}
		if lg != lw {
			return fmt.Sprintf("primera diferencia en la línea %d:\n  tu salida: %q\n  esperado:  %q", i+1, lg, lw)
		}
	}
	return "sin diferencias"
}

func compararConArchivo(t *testing.T, got, ruta string) {
	t.Helper()
	if *actualizar {
		if err := os.WriteFile(ruta, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(ruta)
	if err != nil {
		t.Fatalf("no se pudo leer %s: %v", ruta, err)
	}
	if got != string(want) {
		t.Errorf("la salida no coincide con %s\n%s", ruta, primeraDiferencia(got, string(want)))
	}
}

func TestParsearMovimiento(t *testing.T) {
	validos := []struct {
		linea string
		want  Movimiento
	}{
		{"NO00100010120261101+00000150000", Movimiento{"NO", "001", "000101", "20261101", 150000}},
		{"SU00400040120261111-00000000001", Movimiento{"SU", "004", "000401", "20261111", -1}},
		{"Z 9  A1    20240229+99999999999", Movimiento{"Z", "9", "A1", "20240229", 99999999999}},
	}
	for _, c := range validos {
		got, err := ParsearMovimiento(c.linea)
		if err != nil || got != c.want {
			t.Errorf("ParsearMovimiento(%q) = (%+v, %v); se esperaba (%+v, nil)", c.linea, got, err, c.want)
		}
	}
	invalidos := []struct {
		linea string
		want  error
	}{
		{"", ErrLargoInvalido},
		{"CORTO", ErrLargoInvalido},
		{"NO00100010120261101+000001500000", ErrLargoInvalido},
		{"  00100010120261101+00000150000", ErrClaveVacia},
		{"NO   00010120261101+00000150000", ErrClaveVacia},
		{"NO001      20261101+00000150000", ErrClaveVacia},
		{"NO00100010120261131+00000150000", ErrFechaInvalida},
		{"NO00100010120250229+00000150000", ErrFechaInvalida},
		{"NO0010001012026110A+00000150000", ErrFechaInvalida},
		{"NO00100010120261101 00000150000", ErrImporteInvalido},
		{"NO00100010120261101+0000015000X", ErrImporteInvalido},
		{"NO00100010120261101+-0000150000", ErrImporteInvalido},
	}
	for _, c := range invalidos {
		got, err := ParsearMovimiento(c.linea)
		if err != c.want {
			t.Errorf("ParsearMovimiento(%q) error = %v; se esperaba exactamente %v (sin envolver)", c.linea, err, c.want)
		}
		if got != (Movimiento{}) {
			t.Errorf("ParsearMovimiento(%q) con error debe devolver Movimiento{}", c.linea)
		}
	}
}

func TestLector(t *testing.T) {
	entrada := strings.Join([]string{
		"NO00100010120261101+00000000100",
		"BASURA",
		"",
		"NO00100010220261101+00000000200",
		"NO00100010320261199+00000000300",
		"   ",
		"NO00100010420261101+00000000400",
	}, "\n")
	l := NuevoLector(strings.NewReader(entrada))
	var cuentas []string
	for {
		mov, hay, err := l.Leer()
		if err != nil {
			t.Fatalf("Leer devolvió error: %v", err)
		}
		if !hay {
			break
		}
		cuentas = append(cuentas, mov.Cuenta)
		if len(cuentas) > 10 {
			t.Fatal("Leer no llega nunca al fin de archivo")
		}
	}
	if !slices.Equal(cuentas, []string{"000101", "000102", "000104"}) {
		t.Errorf("cuentas leídas = %v; se esperaba [000101 000102 000104]", cuentas)
	}
	if l.Leidos != 5 {
		t.Errorf("Leidos = %d; se esperaba 5 (las líneas en blanco no cuentan)", l.Leidos)
	}
	want := []Rechazo{
		{2, "BASURA", ErrLargoInvalido},
		{5, "NO00100010320261199+00000000300", ErrFechaInvalida},
	}
	if !slices.Equal(l.Rechazos, want) {
		t.Errorf("Rechazos = %+v; se esperaba %+v", l.Rechazos, want)
	}
	// Después del fin de archivo, seguir llamando devuelve false.
	if _, hay, _ := l.Leer(); hay {
		t.Errorf("Leer después del fin de archivo devolvió hay = true")
	}
}

func encabezadoPrueba(pagina int) string {
	salto := ""
	if pagina > 1 {
		salto = "\f"
	}
	return fmt.Sprintf("%s%-50s PAGINA %3d\n%s\n", salto, "PRUEBA", pagina, strings.Repeat("-", 61))
}

func TestListado(t *testing.T) {
	var sb strings.Builder
	l := NuevoListado(&sb, "PRUEBA", 2)
	for _, s := range []string{"A", "B", "C", "D", "E"} {
		if err := l.Imprimir(s); err != nil {
			t.Fatalf("Imprimir devolvió error: %v", err)
		}
	}
	want := encabezadoPrueba(1) + "A\nB\n" + encabezadoPrueba(2) + "C\nD\n" + encabezadoPrueba(3) + "E\n"
	if sb.String() != want {
		t.Errorf("listado con 2 líneas por página:\n%s", primeraDiferencia(sb.String(), want))
	}
	if l.Paginas() != 3 {
		t.Errorf("Paginas() = %d; se esperaba 3", l.Paginas())
	}

	sb.Reset()
	l = NuevoListado(&sb, "PRUEBA", 0)
	for i := range 100 {
		l.Imprimir(fmt.Sprint(i))
	}
	if l.Paginas() != 1 || strings.Count(sb.String(), "PAGINA") != 1 {
		t.Errorf("con lineasPorPagina = 0 debe haber una sola página; Paginas() = %d", l.Paginas())
	}
}

var totalesEsperados = Totales{
	Leidos: 18, Validos: 13, Rechazados: 5,
	Regiones: 3, Sucursales: 5, Cuentas: 10,
	ImporteTotal: 12347284950, Paginas: 3,
}

func TestProcesarMovimientos(t *testing.T) {
	f, err := os.Open(archivoEntrada)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var listado, rechazos strings.Builder
	tot, err := ProcesarMovimientos(f, &listado, &rechazos, lineasPorPagina)
	if err != nil {
		t.Fatalf("ProcesarMovimientos devolvió error: %v", err)
	}
	if tot != totalesEsperados {
		t.Errorf("Totales =\n  %+v\nse esperaba\n  %+v", tot, totalesEsperados)
	}
	compararConArchivo(t, listado.String(), listadoEsperado)
	compararConArchivo(t, rechazos.String(), rechazosEsperados)
}

func TestProcesarFueraDeSecuencia(t *testing.T) {
	entrada := "NO00100010120261101+00000000100\n" +
		"NO00200010120261101+00000000100\n" +
		"BASURA\n" + // los rechazos no participan del control de secuencia
		"NO00100010220261101+00000000100\n"
	var listado, rechazos strings.Builder
	tot, err := ProcesarMovimientos(strings.NewReader(entrada), &listado, &rechazos, 0)
	if !errors.Is(err, ErrFueraDeSecuencia) {
		t.Errorf("error = %v; se esperaba ErrFueraDeSecuencia", err)
	}
	if tot != (Totales{}) {
		t.Errorf("con error se esperaba Totales{} vacío, se obtuvo %+v", tot)
	}
}

func TestProcesarArchivoVacio(t *testing.T) {
	var listado, rechazos strings.Builder
	tot, err := ProcesarMovimientos(strings.NewReader(""), &listado, &rechazos, 10)
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	if tot != (Totales{Paginas: 1}) {
		t.Errorf("Totales = %+v; se esperaba sólo Paginas: 1", tot)
	}
	want := fmt.Sprintf("%-50s PAGINA   1\n%s\n", Titulo, strings.Repeat("-", 61)) +
		"TOTAL GENERAL                           0,00\n\n" +
		"REGISTROS LEIDOS            0\nREGISTROS VALIDOS           0\nREGISTROS RECHAZADOS        0\n"
	if listado.String() != want {
		t.Errorf("listado con archivo vacío:\n%s", primeraDiferencia(listado.String(), want))
	}
}

func TestEjecutarBatch(t *testing.T) {
	dir := t.TempDir() // carpeta temporal que se borra al terminar el test
	rutaListado := filepath.Join(dir, "listado.txt")
	rutaRechazos := filepath.Join(dir, "rechazos.txt")

	tot, err := EjecutarBatch(archivoEntrada, rutaListado, rutaRechazos, lineasPorPagina)
	if err != nil {
		t.Fatalf("EjecutarBatch devolvió error: %v", err)
	}
	if tot != totalesEsperados {
		t.Errorf("Totales = %+v; se esperaba %+v", tot, totalesEsperados)
	}
	for _, par := range [][2]string{{rutaListado, listadoEsperado}, {rutaRechazos, rechazosEsperados}} {
		got, err := os.ReadFile(par[0])
		if err != nil {
			t.Fatalf("no se generó %s: %v", par[0], err)
		}
		if *actualizar {
			continue
		}
		want, _ := os.ReadFile(par[1])
		if string(got) != string(want) {
			t.Errorf("el archivo generado no coincide con %s (¿te faltó el Flush?)\n%s",
				par[1], primeraDiferencia(string(got), string(want)))
		}
	}

	_, err = EjecutarBatch(filepath.Join(dir, "no_existe.dat"), rutaListado, rutaRechazos, 10)
	if !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("con entrada inexistente: error = %v; se esperaba uno que envuelva fs.ErrNotExist", err)
	}
}
