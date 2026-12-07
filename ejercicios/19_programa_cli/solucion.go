//go:build solucion

package programa

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

func ParsearParametros(args []string) (Parametros, error) {
	fs := flag.NewFlagSet("convertir", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	entrada := fs.String("entrada", "", "archivo de entrada")
	salida := fs.String("salida", "", "archivo de salida")
	formato := fs.String("formato", "csv", "csv o json")
	soloActivos := fs.Bool("solo-activos", false, "grabar sólo clientes activos")
	if err := fs.Parse(args); err != nil {
		return Parametros{}, fmt.Errorf("%w: %v", ErrParametros, err)
	}
	switch {
	case fs.NArg() > 0:
		return Parametros{}, fmt.Errorf("%w: argumentos de más: %v", ErrParametros, fs.Args())
	case *entrada == "":
		return Parametros{}, fmt.Errorf("%w: falta -entrada", ErrParametros)
	case *salida == "":
		return Parametros{}, fmt.Errorf("%w: falta -salida", ErrParametros)
	case *formato != "csv" && *formato != "json":
		return Parametros{}, fmt.Errorf("%w: formato %q (use csv o json)", ErrParametros, *formato)
	}
	return Parametros{Entrada: *entrada, Salida: *salida, Formato: *formato, SoloActivos: *soloActivos}, nil
}

func Ejecutar(args []string, stdout, stderr io.Writer) int {
	p, err := ParsearParametros(args)
	if err != nil {
		fmt.Fprintf(stderr, "ERROR: %v\n", err)
		return RCParametros
	}

	ent, err := os.Open(p.Entrada)
	if err != nil {
		fmt.Fprintf(stderr, "ERROR: %v\n", err)
		return RCErrorArchivo
	}
	defer ent.Close()

	clientes := []Cliente{}
	leidos, rechazados, nro := 0, 0, 0
	sc := bufio.NewScanner(ent)
	for sc.Scan() {
		nro++
		l := sc.Text()
		if strings.TrimSpace(l) == "" {
			continue
		}
		leidos++
		c, err := ParsearRegistro(l)
		if err != nil {
			rechazados++
			fmt.Fprintf(stderr, "RECHAZADO linea %d: %v\n", nro, err)
			continue
		}
		if p.SoloActivos && !c.Activo {
			continue
		}
		clientes = append(clientes, c)
	}
	if err := sc.Err(); err != nil {
		fmt.Fprintf(stderr, "ERROR: %v\n", err)
		return RCErrorArchivo
	}

	sal, err := os.Create(p.Salida)
	if err != nil {
		fmt.Fprintf(stderr, "ERROR: %v\n", err)
		return RCErrorArchivo
	}
	defer sal.Close()
	w := bufio.NewWriter(sal)
	if p.Formato == "json" {
		enc := json.NewEncoder(w)
		enc.SetIndent("", "  ")
		err = enc.Encode(clientes)
	} else {
		fmt.Fprintln(w, EncabezadoCSV)
		for _, c := range clientes {
			fmt.Fprintln(w, LineaCSV(c))
		}
	}
	if err == nil {
		err = w.Flush()
	}
	if err != nil {
		fmt.Fprintf(stderr, "ERROR: %v\n", err)
		return RCErrorArchivo
	}

	fmt.Fprintf(stdout, "LEIDOS %d GRABADOS %d RECHAZADOS %d\n", leidos, len(clientes), rechazados)
	if rechazados > 0 {
		return RCAdvertencia
	}
	return RCOk
}
