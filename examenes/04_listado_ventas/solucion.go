//go:build solucion

package ventas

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

func ParsearVenta(linea string) (Venta, error) {
	if len(linea) != LargoRegistro {
		return Venta{}, fmt.Errorf("%w: %d", ErrLargoInvalido, len(linea))
	}
	zona := strings.TrimRight(linea[0:3], " ")
	vendedor := strings.TrimRight(linea[3:7], " ")
	fecha := linea[7:15]
	factura := strings.TrimRight(linea[15:25], " ")
	importe := linea[25:35]
	if strings.TrimSpace(zona) == "" || strings.TrimSpace(vendedor) == "" || strings.TrimSpace(factura) == "" {
		return Venta{}, ErrCampoVacio
	}
	if !sonDigitos(fecha) {
		return Venta{}, fmt.Errorf("%w: %q", ErrFechaInvalida, fecha)
	}
	if _, err := time.Parse("20060102", fecha); err != nil {
		return Venta{}, fmt.Errorf("%w: %q", ErrFechaInvalida, fecha)
	}
	if !sonDigitos(importe) {
		return Venta{}, fmt.Errorf("%w: %q", ErrImporteInvalido, importe)
	}
	imp, _ := strconv.ParseInt(importe, 10, 64)
	if imp == 0 {
		return Venta{}, fmt.Errorf("%w: cero", ErrImporteInvalido)
	}
	return Venta{Zona: zona, Vendedor: vendedor, Fecha: fecha, Factura: factura, Importe: imp}, nil
}

func Comision(total int64) int64 {
	const limite = 100000000
	base := min(total, limite)
	excedente := max(total-limite, 0)
	return (base*300 + excedente*500 + 5000) / 10000
}

// paginador imprime líneas con encabezado y salto de página.
type paginador struct {
	w         io.Writer
	fecha     string
	porPagina int
	pagina    int
	lineas    int
	err       error
}

func (p *paginador) linea(texto string) {
	if p.err != nil {
		return
	}
	if p.pagina == 0 || (p.porPagina > 0 && p.lineas >= p.porPagina) {
		p.pagina++
		p.lineas = 0
		if p.pagina > 1 {
			_, p.err = io.WriteString(p.w, "\f")
		}
		if p.err == nil {
			_, p.err = fmt.Fprintf(p.w, "%-40s FECHA %s  PAGINA %3d\n%-4s %-4s %5s %16s %14s\n%s\n",
				"LISTADO DE VENTAS POR ZONA Y VENDEDOR", p.fecha, p.pagina,
				"ZONA", "VEND", "FACT", "TOTAL", "COMISION", strings.Repeat("-", 47))
		}
	}
	if p.err == nil {
		_, p.err = fmt.Fprintln(p.w, texto)
		p.lineas++
	}
}

func Procesar(entrada io.Reader, listado io.Writer, lineasPorPagina int, fechaProceso string) (Resumen, error) {
	fecha := fechaProceso
	if len(fecha) == 8 {
		fecha = fecha[6:8] + "/" + fecha[4:6] + "/" + fecha[0:4]
	}
	pag := &paginador{w: listado, fecha: fecha, porPagina: lineasPorPagina}
	var res Resumen

	sc := bufio.NewScanner(entrada)
	nroLinea := 0
	var anterior Venta
	hayAnterior := false
	leer := func() (Venta, bool, error) {
		for sc.Scan() {
			nroLinea++
			linea := sc.Text()
			if strings.TrimSpace(linea) == "" {
				continue
			}
			res.Leidos++
			v, err := ParsearVenta(linea)
			if err != nil {
				res.Rechazados = append(res.Rechazados, nroLinea)
				continue
			}
			if hayAnterior && cmp.Or(cmp.Compare(v.Zona, anterior.Zona), cmp.Compare(v.Vendedor, anterior.Vendedor)) < 0 {
				return v, false, fmt.Errorf("%w: línea %d", ErrFueraDeSecuencia, nroLinea)
			}
			anterior, hayAnterior = v, true
			return v, true, nil
		}
		return Venta{}, false, sc.Err()
	}

	v, hay, err := leer()
	for hay {
		zona := TotalZona{Zona: v.Zona}
		for hay && v.Zona == zona.Zona {
			vend := TotalVendedor{Vendedor: v.Vendedor}
			for hay && v.Zona == zona.Zona && v.Vendedor == vend.Vendedor {
				vend.Facturas++
				vend.Total += v.Importe
				res.Validos++
				v, hay, err = leer()
			}
			vend.Comision = Comision(vend.Total)
			pag.linea(fmt.Sprintf("%-4s %-4s %5d %16s %14s", zona.Zona, vend.Vendedor, vend.Facturas, Importe(vend.Total), Importe(vend.Comision)))
			zona.Vendedores = append(zona.Vendedores, vend)
			zona.Facturas += vend.Facturas
			zona.Total += vend.Total
			zona.Comision += vend.Comision
		}
		pag.linea(fmt.Sprintf("%-9s %5d %16s %14s", "TOTAL "+zona.Zona, zona.Facturas, Importe(zona.Total), Importe(zona.Comision)))
		pag.linea("")
		res.Zonas = append(res.Zonas, zona)
		res.Facturas += zona.Facturas
		res.Total += zona.Total
		res.Comision += zona.Comision
	}
	if err != nil {
		return Resumen{}, err
	}
	pag.linea(fmt.Sprintf("%-9s %5d %16s %14s", "TOTAL", res.Facturas, Importe(res.Total), Importe(res.Comision)))
	pag.linea("")
	pag.linea(fmt.Sprintf("LEIDOS %d  VALIDOS %d  RECHAZADOS %d", res.Leidos, res.Validos, len(res.Rechazados)))
	if pag.err != nil {
		return Resumen{}, pag.err
	}
	res.Paginas = pag.pagina
	return res, nil
}

func Ejecutar(rutaEntrada, rutaListado string, lineasPorPagina int, fechaProceso string) (Resumen, error) {
	ent, err := os.Open(rutaEntrada)
	if err != nil {
		return Resumen{}, fmt.Errorf("abrir entrada: %w", err)
	}
	defer ent.Close()
	sal, err := os.Create(rutaListado)
	if err != nil {
		return Resumen{}, fmt.Errorf("crear listado: %w", err)
	}
	defer sal.Close()
	w := bufio.NewWriter(sal)
	res, err := Procesar(ent, w, lineasPorPagina, fechaProceso)
	if errFlush := w.Flush(); err == nil && errFlush != nil {
		err = errFlush
	}
	if err != nil {
		return Resumen{}, err
	}
	return res, nil
}
