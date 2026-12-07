// Programa progreso: corre los tests de ejercicios y exámenes y muestra un
// tablero con el avance de cada módulo y la nota de cada examen.
//
// Uso (desde la carpeta raíz del proyecto):
//
//	go run ./cmd/progreso                 todo
//	go run ./cmd/progreso ejercicios      sólo ejercicios
//	go run ./cmd/progreso examenes        sólo exámenes
//	go run ./cmd/progreso 04              módulos/exámenes cuyo nombre contiene "04"
//	go run ./cmd/progreso -v 03           además lista cada test (OK / FALLA)
//	go run ./cmd/progreso -solucion       corre contra las soluciones (para instructores)
package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

const modulo = "gonatural/"

// evento es una línea de la salida de "go test -json".
type evento struct {
	Action      string
	Package     string
	Test        string
	Output      string
	ImportPath  string
	FailedBuild string
}

type paquete struct {
	nombre     string
	tests      map[string]string // test -> "pass" / "fail" / "skip"
	orden      []string
	noCompila  bool
	salidaComp []string
}

var rePuntos = regexp.MustCompile(`^TestP(\d+)_`)

func main() {
	verbose := flag.Bool("v", false, "mostrar el resultado de cada test")
	solucion := flag.Bool("solucion", false, "correr contra las soluciones (build tag solucion)")
	flag.Parse()

	filtros := flag.Args()
	args := []string{"test", "-json", "-count=1"}
	if *solucion {
		args = append(args, "-tags", "solucion")
	}
	args = append(args, "./ejercicios/...", "./examenes/...")

	fmt.Println("Ejecutando tests... (puede tardar unos segundos)")
	cmd := exec.Command("go", args...)
	var salida, errores bytes.Buffer
	cmd.Stdout = &salida
	cmd.Stderr = &errores
	_ = cmd.Run() // go test devuelve exit 1 si algún test falla: es lo esperado

	paquetes := map[string]*paquete{}
	obtener := func(nombre string) *paquete {
		nombre = strings.TrimPrefix(nombre, modulo)
		// "pkg [pkg.test]" (paquete de test) se cuenta como el mismo paquete.
		nombre, _, _ = strings.Cut(nombre, " [")
		p, ok := paquetes[nombre]
		if !ok {
			p = &paquete{nombre: nombre, tests: map[string]string{}}
			paquetes[nombre] = p
		}
		return p
	}

	sc := bufio.NewScanner(&salida)
	sc.Buffer(make([]byte, 1024*1024), 1024*1024)
	for sc.Scan() {
		var e evento
		if err := json.Unmarshal(sc.Bytes(), &e); err != nil {
			continue
		}
		switch {
		case e.Action == "build-output":
			p := obtener(e.ImportPath)
			p.salidaComp = append(p.salidaComp, strings.TrimRight(e.Output, "\n"))
		case e.Package == "":
			continue
		case e.Test == "" && e.Action == "fail" && e.FailedBuild != "":
			obtener(e.Package).noCompila = true
		case e.Test == "" && e.Action == "output" && strings.Contains(e.Output, "[build failed]"):
			obtener(e.Package).noCompila = true
		case e.Test != "" && !strings.Contains(e.Test, "/") &&
			(e.Action == "pass" || e.Action == "fail" || e.Action == "skip"):
			p := obtener(e.Package)
			if _, ya := p.tests[e.Test]; !ya {
				p.orden = append(p.orden, e.Test)
			}
			p.tests[e.Test] = e.Action
		case e.Test == "" && e.Action != "":
			obtener(e.Package)
		}
	}
	// Los errores de compilación de versiones viejas de Go salen por stderr.
	for _, linea := range strings.Split(errores.String(), "\n") {
		if strings.HasPrefix(linea, "# "+modulo) {
			obtener(strings.TrimPrefix(linea, "# ")).noCompila = true
		}
	}

	nombres := make([]string, 0, len(paquetes))
	for n := range paquetes {
		if strings.HasPrefix(n, "ejercicios/") || strings.HasPrefix(n, "examenes/") {
			nombres = append(nombres, n)
		}
	}
	sort.Strings(nombres)

	coincide := func(n string) bool {
		if len(filtros) == 0 {
			return true
		}
		for _, f := range filtros {
			if strings.Contains(n, f) {
				return true
			}
		}
		return false
	}

	var totalOK, totalTests int
	mostrados := 0
	encabezado := ""
	for _, n := range nombres {
		p := paquetes[n]
		if !coincide(n) || (len(p.orden) == 0 && !p.noCompila) {
			continue // filtrado, o paquete sin tests (ej.: programas en cmd/)
		}
		esExamen := strings.HasPrefix(n, "examenes/")
		seccion := "EJERCICIOS"
		if esExamen {
			seccion = "EXÁMENES"
		}
		if seccion != encabezado {
			encabezado = seccion
			fmt.Printf("\n%s\n%s\n", seccion, strings.Repeat("=", 72))
		}
		mostrados++

		if p.noCompila {
			fmt.Printf("%-42s  NO COMPILA\n", n)
			for i, l := range p.salidaComp {
				if i >= 6 {
					fmt.Println("      ...")
					break
				}
				fmt.Println("      " + l)
			}
			continue
		}

		ok := 0
		puntos, puntosMax := 0, 0
		for _, t := range p.orden {
			pts := 0
			if m := rePuntos.FindStringSubmatch(t); m != nil {
				pts, _ = strconv.Atoi(m[1])
			}
			puntosMax += pts
			if p.tests[t] == "pass" {
				ok++
				puntos += pts
			}
		}
		totalOK += ok
		totalTests += len(p.orden)

		if esExamen {
			estado := "DESAPROBADO"
			if puntos >= 60 {
				estado = "APROBADO"
			}
			fmt.Printf("%-42s  %s  nota %3d/%d  %s\n", n, barra(puntos, puntosMax), puntos, puntosMax, estado)
		} else {
			marca := ""
			if ok == len(p.orden) && ok > 0 {
				marca = "  COMPLETO"
			}
			fmt.Printf("%-42s  %s  %2d/%-2d tests%s\n", n, barra(ok, len(p.orden)), ok, len(p.orden), marca)
		}

		if *verbose {
			for _, t := range p.orden {
				res := "FALLA"
				if p.tests[t] == "pass" {
					res = "OK   "
				}
				fmt.Printf("      [%s] %s\n", res, t)
			}
		}
	}

	if mostrados == 0 {
		fmt.Println("\nNo se encontraron paquetes. ¿Estás en la carpeta raíz del proyecto?")
		if errores.Len() > 0 {
			fmt.Println(errores.String())
		}
		os.Exit(1)
	}
	fmt.Printf("\n%s\nTOTAL: %d de %d tests pasando\n", strings.Repeat("-", 72), totalOK, totalTests)
	fmt.Println("Detalle de un módulo:  go test -v ./ejercicios/01_variables/")
}

func barra(n, total int) string {
	const ancho = 20
	llenos := 0
	if total > 0 {
		llenos = n * ancho / total
	}
	return "[" + strings.Repeat("#", llenos) + strings.Repeat(".", ancho-llenos) + "]"
}
