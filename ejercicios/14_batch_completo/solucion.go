//go:build solucion

package batch

import (
	"bufio"
	"cmp"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"
)

func sonDigitos(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

func ParsearMovimiento(linea string) (Movimiento, error) {
	if len(linea) != LargoMovimiento {
		return Movimiento{}, ErrLargoInvalido
	}
	region := strings.TrimRight(linea[0:2], " ")
	sucursal := strings.TrimRight(linea[2:5], " ")
	cuenta := strings.TrimRight(linea[5:11], " ")
	if strings.TrimSpace(region) == "" || strings.TrimSpace(sucursal) == "" || strings.TrimSpace(cuenta) == "" {
		return Movimiento{}, ErrClaveVacia
	}
	fecha := linea[11:19]
	if !sonDigitos(fecha) {
		return Movimiento{}, ErrFechaInvalida
	}
	if _, err := time.Parse("20060102", fecha); err != nil {
		return Movimiento{}, ErrFechaInvalida
	}
	signo, digitos := linea[19], linea[20:31]
	if (signo != '+' && signo != '-') || !sonDigitos(digitos) {
		return Movimiento{}, ErrImporteInvalido
	}
	importe, _ := strconv.ParseInt(digitos, 10, 64)
	if signo == '-' {
		importe = -importe
	}
	return Movimiento{Region: region, Sucursal: sucursal, Cuenta: cuenta, Fecha: fecha, Importe: importe}, nil
}

func NuevoLector(r io.Reader) *Lector {
	return &Lector{sc: bufio.NewScanner(r)}
}

func (l *Lector) Leer() (Movimiento, bool, error) {
	for l.sc.Scan() {
		l.nro++
		linea := l.sc.Text()
		if strings.TrimSpace(linea) == "" {
			continue
		}
		l.Leidos++
		mov, err := ParsearMovimiento(linea)
		if err != nil {
			l.Rechazos = append(l.Rechazos, Rechazo{NroRegistro: l.nro, Linea: linea, Err: err})
			continue
		}
		return mov, true, nil
	}
	return Movimiento{}, false, l.sc.Err()
}

func NuevoListado(w io.Writer, titulo string, lineasPorPagina int) *Listado {
	return &Listado{w: w, titulo: titulo, lineasPorPagina: lineasPorPagina}
}

func (l *Listado) encabezado() error {
	l.pagina++
	l.lineasEnPagina = 0
	salto := ""
	if l.pagina > 1 {
		salto = "\f"
	}
	_, err := fmt.Fprintf(l.w, "%s%-50s PAGINA %3d\n%s\n", salto, l.titulo, l.pagina, strings.Repeat("-", 61))
	return err
}

func (l *Listado) Imprimir(texto string) error {
	if l.pagina == 0 || (l.lineasPorPagina > 0 && l.lineasEnPagina >= l.lineasPorPagina) {
		if err := l.encabezado(); err != nil {
			return err
		}
	}
	l.lineasEnPagina++
	_, err := fmt.Fprintln(l.w, texto)
	return err
}

func (l *Listado) Paginas() int {
	return l.pagina
}

func compararClave(a, b Movimiento) int {
	return cmp.Or(
		cmp.Compare(a.Region, b.Region),
		cmp.Compare(a.Sucursal, b.Sucursal),
		cmp.Compare(a.Cuenta, b.Cuenta),
	)
}

func ProcesarMovimientos(entrada io.Reader, listado, rechazos io.Writer, lineasPorPagina int) (Totales, error) {
	lector := NuevoLector(entrada)
	lst := NuevoListado(listado, Titulo, lineasPorPagina)
	var tot Totales

	var errEscritura error
	imprimir := func(formato string, args ...any) {
		if errEscritura == nil {
			errEscritura = lst.Imprimir(fmt.Sprintf(formato, args...))
		}
	}

	// 1100-LEER con control de secuencia.
	var anterior Movimiento
	hayAnterior := false
	leer := func() (Movimiento, bool, error) {
		mov, hay, err := lector.Leer()
		if err != nil || !hay {
			return mov, false, err
		}
		if hayAnterior && compararClave(mov, anterior) < 0 {
			return mov, false, fmt.Errorf("%w: registro %d", ErrFueraDeSecuencia, lector.nro)
		}
		anterior, hayAnterior = mov, true
		return mov, true, nil
	}

	mov, hay, err := leer()
	for hay {
		region := mov.Region
		var totRegion int64
		tot.Regiones++
		imprimir("REGION %s", region)
		for hay && mov.Region == region {
			sucursal := mov.Sucursal
			var totSucursal int64
			tot.Sucursales++
			imprimir("  SUCURSAL %s", sucursal)
			for hay && mov.Region == region && mov.Sucursal == sucursal {
				cuenta := mov.Cuenta
				var totCuenta int64
				cantidad := 0
				tot.Cuentas++
				for hay && mov.Region == region && mov.Sucursal == sucursal && mov.Cuenta == cuenta {
					totCuenta += mov.Importe
					cantidad++
					tot.Validos++
					mov, hay, err = leer()
				}
				imprimir("    CUENTA %-6s MOVS %4d %16s", cuenta, cantidad, Importe(totCuenta))
				totSucursal += totCuenta
			}
			imprimir("  TOTAL SUCURSAL %-3s %23s", sucursal, Importe(totSucursal))
			totRegion += totSucursal
		}
		imprimir("TOTAL REGION %-2s %28s", region, Importe(totRegion))
		imprimir("")
		tot.ImporteTotal += totRegion
	}
	if err != nil {
		return Totales{}, err
	}

	tot.Leidos = lector.Leidos
	tot.Rechazados = len(lector.Rechazos)
	imprimir("TOTAL GENERAL %30s", Importe(tot.ImporteTotal))
	imprimir("")
	imprimir("REGISTROS LEIDOS     %8d", tot.Leidos)
	imprimir("REGISTROS VALIDOS    %8d", tot.Validos)
	imprimir("REGISTROS RECHAZADOS %8d", tot.Rechazados)
	if errEscritura != nil {
		return Totales{}, errEscritura
	}

	for _, r := range lector.Rechazos {
		if _, err := fmt.Fprintf(rechazos, "%06d %-20s %s\n", r.NroRegistro, r.Err.Error(), r.Linea); err != nil {
			return Totales{}, err
		}
	}
	tot.Paginas = lst.Paginas()
	return tot, nil
}

func EjecutarBatch(rutaEntrada, rutaListado, rutaRechazos string, lineasPorPagina int) (Totales, error) {
	entrada, err := os.Open(rutaEntrada)
	if err != nil {
		return Totales{}, fmt.Errorf("abrir entrada: %w", err)
	}
	defer entrada.Close()

	archListado, err := os.Create(rutaListado)
	if err != nil {
		return Totales{}, fmt.Errorf("crear listado: %w", err)
	}
	defer archListado.Close()

	archRechazos, err := os.Create(rutaRechazos)
	if err != nil {
		return Totales{}, fmt.Errorf("crear rechazos: %w", err)
	}
	defer archRechazos.Close()

	wListado := bufio.NewWriter(archListado)
	wRechazos := bufio.NewWriter(archRechazos)
	tot, err := ProcesarMovimientos(entrada, wListado, wRechazos, lineasPorPagina)
	// Se graba lo que haya aunque el proceso haya fallado (sirve para diagnosticar).
	errFlush1 := wListado.Flush()
	errFlush2 := wRechazos.Flush()
	if err != nil {
		return Totales{}, err
	}
	if errFlush1 != nil {
		return Totales{}, errFlush1
	}
	if errFlush2 != nil {
		return Totales{}, errFlush2
	}
	return tot, nil
}
