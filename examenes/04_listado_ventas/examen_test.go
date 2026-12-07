package ventas

import (
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// Sólo para instructores: go test -tags solucion ./examenes/04_listado_ventas/ -actualizar
var actualizar = flag.Bool("actualizar", false, "regenera los archivos esperados de testdata")

const (
	archivoVentas = "testdata/ventas.dat"
	fechaProceso  = "20261206"
)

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

func procesarArchivo(t *testing.T, lineasPorPagina int) (Resumen, string) {
	t.Helper()
	f, err := os.Open(archivoVentas)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var sb strings.Builder
	res, err := Procesar(f, &sb, lineasPorPagina, fechaProceso)
	if err != nil {
		t.Fatalf("Procesar devolvió error: %v", err)
	}
	return res, sb.String()
}

func TestP10_ParsearVenta(t *testing.T) {
	got, err := ParsearVenta("NOR00012026110100000123450001500000")
	want := Venta{"NOR", "0001", "20261101", "0000012345", 1500000}
	if err != nil || got != want {
		t.Errorf("ParsearVenta = (%+v, %v); se esperaba (%+v, nil)", got, err, want)
	}
	got, err = ParsearVenta("N  A   20240229FC-1      9999999999")
	want = Venta{"N", "A", "20240229", "FC-1", 9999999999}
	if err != nil || got != want {
		t.Errorf("ParsearVenta = (%+v, %v); se esperaba (%+v, nil)", got, err, want)
	}
	invalidos := []struct {
		linea string
		want  error
	}{
		{"", ErrLargoInvalido},
		{"NOR00012026110100000123450001500000 ", ErrLargoInvalido},
		{"   00012026110100000123450001500000", ErrCampoVacio},
		{"NOR    2026110100000123450001500000", ErrCampoVacio},
		{"NOR000120261101          0001500000", ErrCampoVacio},
		{"NOR00012026023000000123450001500000", ErrFechaInvalida},
		{"NOR0001AAAAMMDD00000123450001500000", ErrFechaInvalida},
		{"NOR00012026110100000123450000000000", ErrImporteInvalido},
		{"NOR0001202611010000012345000150000-", ErrImporteInvalido},
		{"NOR00012026110100000123450001 50000", ErrImporteInvalido},
	}
	for _, c := range invalidos {
		got, err := ParsearVenta(c.linea)
		if !errors.Is(err, c.want) {
			t.Errorf("ParsearVenta(%q) error = %v; se esperaba %v", c.linea, err, c.want)
		}
		if got != (Venta{}) {
			t.Errorf("ParsearVenta(%q) con error debe devolver Venta{}", c.linea)
		}
	}
}

func TestP10_Comision(t *testing.T) {
	casos := map[int64]int64{
		0:         0,
		10000:     300,      // 100,00 -> 3,00
		100000000: 3000000,  // 1.000.000,00 -> 30.000,00
		150000000: 5500000,  // 1.500.000,00 -> 55.000,00
		100000001: 3000000,  // 0,01 de excedente -> 0,0005 -> 0
		100000010: 3000001,  // 0,10 de excedente -> 0,005 -> 0,01
		50:        2,        // 0,50 * 3% = 0,015 -> 0,02
		12345:     370,      // 123,45 * 3% = 3,7035 -> 3,70
		501500050: 23075003, // 30.000 + 200.750,0025 -> 230.750,03
	}
	for total, want := range casos {
		if got := Comision(total); got != want {
			t.Errorf("Comision(%d) = %d; se esperaba %d", total, got, want)
		}
	}
}

func TestP20_Resumen(t *testing.T) {
	res, _ := procesarArchivo(t, 0)
	want := Resumen{
		Leidos: 15, Validos: 11, Rechazados: []int{5, 9, 10, 12},
		Zonas: []TotalZona{
			{"CEN", []TotalVendedor{
				{"0001", 3, 501500050, 23075003},
				{"0002", 1, 10000000, 300000},
				{"0003", 1, 99999999, 3000000},
			}, 5, 611500049, 26375003},
			{"NOR", []TotalVendedor{
				{"0001", 1, 12345, 370},
				{"0005", 2, 123456790, 4172840},
			}, 3, 123469135, 4173210},
			{"SUR", []TotalVendedor{
				{"0007", 2, 100000001, 3000000},
				{"0008", 1, 33333333, 1000000},
			}, 3, 133333334, 4000000},
		},
		Facturas: 11, Total: 868302518, Comision: 34548213, Paginas: 1,
	}
	if !reflect.DeepEqual(res, want) {
		t.Errorf("Resumen =\n  %+v\nse esperaba\n  %+v", res, want)
	}
}

func TestP20_ListadoSinPaginar(t *testing.T) {
	_, listado := procesarArchivo(t, 0)
	compararConArchivo(t, listado, "testdata/listado_sin_paginar.txt")
}

func TestP15_Paginacion(t *testing.T) {
	res, listado := procesarArchivo(t, 4)
	if res.Paginas != 4 {
		t.Errorf("con 4 líneas por página: Paginas = %d; se esperaba 4", res.Paginas)
	}
	if n := strings.Count(listado, "\f"); n != 3 {
		t.Errorf("cantidad de saltos de página (\\f) = %d; se esperaba 3", n)
	}
	compararConArchivo(t, listado, "testdata/listado_paginado.txt")

	var sb strings.Builder
	res, err := Procesar(strings.NewReader(""), &sb, 10, fechaProceso)
	if err != nil || res.Paginas != 1 || !strings.HasPrefix(sb.String(), "LISTADO DE VENTAS") {
		t.Errorf("con archivo vacío debe imprimirse igual la página 1 con los totales; Paginas=%d err=%v", res.Paginas, err)
	}
}

func TestP10_ControlDeSecuencia(t *testing.T) {
	entrada := "SUR00012026110100000000010000000100\n" +
		"SUR00022026110100000000020000000100\n" +
		"XX\n" + // los inválidos no cuentan para la secuencia
		"SUR00012026110100000000030000000100\n"
	var sb strings.Builder
	res, err := Procesar(strings.NewReader(entrada), &sb, 0, fechaProceso)
	if !errors.Is(err, ErrFueraDeSecuencia) {
		t.Errorf("vendedor fuera de secuencia: error = %v; se esperaba ErrFueraDeSecuencia", err)
	}
	if !reflect.DeepEqual(res, Resumen{}) {
		t.Errorf("con error se esperaba Resumen{} vacío")
	}
	entrada = "SUR00012026110100000000010000000100\nCEN00012026110100000000020000000100\n"
	if _, err := Procesar(strings.NewReader(entrada), &sb, 0, fechaProceso); !errors.Is(err, ErrFueraDeSecuencia) {
		t.Errorf("zona fuera de secuencia: error = %v; se esperaba ErrFueraDeSecuencia", err)
	}
	entrada = "SUR00012026110100000000010000000100\nSUR00012026110100000000020000000100\n"
	if _, err := Procesar(strings.NewReader(entrada), &sb, 0, fechaProceso); err != nil {
		t.Errorf("claves iguales están permitidas; error = %v", err)
	}
}

func TestP15_EjecutarConArchivos(t *testing.T) {
	dir := t.TempDir()
	salida := filepath.Join(dir, "listado.txt")
	res, err := Ejecutar(archivoVentas, salida, 4, fechaProceso)
	if err != nil {
		t.Fatalf("Ejecutar devolvió error: %v", err)
	}
	if res.Paginas != 4 || !slices.Equal(res.Rechazados, []int{5, 9, 10, 12}) {
		t.Errorf("Ejecutar: Paginas=%d Rechazados=%v; se esperaba 4 y [5 9 10 12]", res.Paginas, res.Rechazados)
	}
	got, err := os.ReadFile(salida)
	if err != nil {
		t.Fatalf("no se generó el listado: %v", err)
	}
	if !*actualizar {
		want, _ := os.ReadFile("testdata/listado_paginado.txt")
		if string(got) != string(want) {
			t.Errorf("el archivo generado no coincide (¿te faltó el Flush?)\n%s", primeraDiferencia(string(got), string(want)))
		}
	}
	_, err = Ejecutar(filepath.Join(dir, "no_existe.dat"), salida, 4, fechaProceso)
	if !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("con entrada inexistente: error = %v; se esperaba uno que envuelva fs.ErrNotExist", err)
	}
}
