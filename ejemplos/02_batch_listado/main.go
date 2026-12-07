// Ejemplo 02 — Un programa batch clásico escrito en Go.
//
// Lee un archivo secuencial de clientes de ancho fijo (el layout del módulo 07),
// valida cada registro, imprime un listado y totales de control.
// Está organizado como un programa Natural batch: INICIO / PROCESO / FIN.
//
// Ejecutar (desde la raíz del proyecto):
//
//	go run ./ejemplos/02_batch_listado
//	go run ./ejemplos/02_batch_listado otro_archivo.dat
package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// ---------- DEFINE DATA ----------

// Cliente = el REDEFINE de #REGISTRO (ver ejercicios/07_registros_fijos/doc.go).
type Cliente struct {
	ID     int
	Nombre string
	Saldo  int64
	Activo bool
}

// Totales de control (los #CONTADORES de siempre).
type Totales struct {
	Leidos      int
	Validos     int
	Rechazados  int
	Activos     int
	SaldoActivo int64
}

// ---------- PROGRAMA ----------

func main() {
	nombreArchivo := "ejemplos/02_batch_listado/clientes.dat"
	if len(os.Args) > 1 {
		nombreArchivo = os.Args[1]
	}

	// INICIO: DEFINE WORK FILE 1
	archivo, err := os.Open(nombreArchivo)
	if err != nil {
		// El archivo no existe o no se puede abrir: TERMINATE 8.
		fmt.Fprintln(os.Stderr, "ERROR AL ABRIR:", err)
		os.Exit(8)
	}
	defer archivo.Close() // CLOSE WORK FILE automático al terminar main

	imprimirEncabezado()

	// PROCESO: READ WORK FILE 1 #REGISTRO ... END-WORK
	var tot Totales
	lector := bufio.NewScanner(archivo)
	for lector.Scan() {
		tot.Leidos++
		cli, err := parsear(lector.Text())
		if err != nil {
			tot.Rechazados++
			fmt.Printf("*** REGISTRO %d RECHAZADO: %v\n", tot.Leidos, err)
			continue
		}
		tot.Validos++
		if cli.Activo {
			tot.Activos++
			tot.SaldoActivo += cli.Saldo
		}
		imprimirDetalle(cli)
	}
	if err := lector.Err(); err != nil {
		fmt.Fprintln(os.Stderr, "ERROR DE LECTURA:", err)
		os.Exit(12)
	}

	// FIN (lo que iría en AT END OF FILE)
	imprimirTotales(tot)
}

func parsear(linea string) (Cliente, error) {
	if len(linea) != 39 {
		return Cliente{}, fmt.Errorf("largo %d, se esperaba 39", len(linea))
	}
	id, err := strconv.Atoi(linea[0:6])
	if err != nil {
		return Cliente{}, fmt.Errorf("ID no numérico %q", linea[0:6])
	}
	saldo, err := strconv.ParseInt(linea[27:38], 10, 64)
	if err != nil || (linea[26] != '+' && linea[26] != '-') {
		return Cliente{}, fmt.Errorf("saldo inválido %q", linea[26:38])
	}
	if linea[26] == '-' {
		saldo = -saldo
	}
	estado := linea[38]
	if estado != 'A' && estado != 'B' {
		return Cliente{}, fmt.Errorf("estado inválido %q", estado)
	}
	return Cliente{
		ID:     id,
		Nombre: strings.TrimRight(linea[6:26], " "),
		Saldo:  saldo,
		Activo: estado == 'A',
	}, nil
}

func imprimirEncabezado() {
	fmt.Println("LISTADO DE CLIENTES")
	fmt.Println(strings.Repeat("=", 60))
	fmt.Printf("%-6s  %-20s  %16s  %s\n", "ID", "NOMBRE", "SALDO", "ESTADO")
	fmt.Println(strings.Repeat("-", 60))
}

func imprimirDetalle(c Cliente) {
	estado := "BAJA"
	if c.Activo {
		estado = "ACTIVO"
	}
	fmt.Printf("%06d  %-20s  %16s  %s\n", c.ID, c.Nombre, formatear(c.Saldo), estado)
}

func imprimirTotales(t Totales) {
	fmt.Println(strings.Repeat("-", 60))
	fmt.Printf("REGISTROS LEIDOS    : %6d\n", t.Leidos)
	fmt.Printf("REGISTROS VALIDOS   : %6d\n", t.Validos)
	fmt.Printf("REGISTROS RECHAZADOS: %6d\n", t.Rechazados)
	fmt.Printf("CLIENTES ACTIVOS    : %6d\n", t.Activos)
	fmt.Printf("SALDO ACTIVOS       : %s\n", formatear(t.SaldoActivo))
}

// formatear = MOVE EDITED con (EM=-ZZZ.ZZZ.ZZ9,99) (resuelve el ejercicio 4.4).
func formatear(centavos int64) string {
	signo := ""
	if centavos < 0 {
		signo = "-"
		centavos = -centavos
	}
	entera := strconv.FormatInt(centavos/100, 10)
	var b strings.Builder
	for i, c := range entera {
		if i > 0 && (len(entera)-i)%3 == 0 {
			b.WriteByte('.')
		}
		b.WriteRune(c)
	}
	return fmt.Sprintf("%s%s,%02d", signo, b.String(), centavos%100)
}
