# Examen 4 — Listado de ventas con corte de control (programa batch completo)

**Temas evaluados:** lectura de archivo de ancho fijo, validación y rechazos, lectura anticipada,
corte de control de 2 niveles, control de secuencia, comisiones con redondeo, listado
paginado, manejo de archivos reales.
**Tiempo sugerido:** 3 horas. **Puntaje:** 100 puntos. **Aprobación:** 60 puntos.

Trabajás en `examen.go`. Tipos, errores y `Importe()` están en `tipos.go`.
Te conviene haber hecho antes el módulo `14_batch_completo`.

```
go test ./examenes/04_listado_ventas/
go run ./cmd/progreso examenes
```

---

## Archivo de entrada: VENTAS (ordenado por ZONA y VENDEDOR)

| Campo | Posiciones | Formato Natural | Observación |
|---|---|---|---|
| ZONA | 1 – 3 | (A3) | |
| VENDEDOR | 4 – 7 | (A4) | |
| FECHA | 8 – 15 | (N8) | AAAAMMDD |
| FACTURA | 16 – 25 | (A10) | |
| IMPORTE | 26 – 35 | (N8.2) | sin signo |

Largo: **35**. Ejemplo: `NOR00012026110100000123450001500000`
(zona `NOR`, vendedor `0001`, fecha `20261101`, factura `0000012345`, importe `15.000,00`).

### Validaciones de `ParsearVenta` (en este orden)

| Regla | Error |
|---|---|
| Largo distinto de 35 | `ErrLargoInvalido` |
| ZONA, VENDEDOR o FACTURA en blanco | `ErrCampoVacio` |
| FECHA no numérica o inexistente | `ErrFechaInvalida` |
| IMPORTE no numérico o igual a cero | `ErrImporteInvalido` |

Zona, vendedor y factura se guardan sin espacios a la derecha. El error puede ir envuelto.

## Comisión del vendedor

Se calcula sobre el **total vendido por el vendedor en la zona**:

- 3% sobre lo vendido hasta 1.000.000,00 (100.000.000 centavos)
- 5% sobre el excedente

Se suman ambas partes y se redondea **una sola vez** (mitad hacia arriba):
`(hasta_limite × 300 + excedente × 500) / 10000` redondeado.

Ejemplo: 1.500.000,00 ⇒ 30.000,00 + 25.000,00 = 55.000,00.

## `Procesar(entrada io.Reader, listado io.Writer, lineasPorPagina int, fechaProceso string) (Resumen, error)`

Lee el archivo con **lectura anticipada**:

- Líneas en blanco: se ignoran (no cuentan como leídas, pero sí para el número de línea).
- Registros inválidos: se cuentan como leídos y su **número de línea física** se agrega a
  `Resumen.Rechazados`. No participan del proceso.
- **Control de secuencia** sobre los válidos: si (ZONA, VENDEDOR) es menor que la del anterior,
  devolver `Resumen{}` y un error que envuelva `ErrFueraDeSecuencia`.
- **Corte de control** por ZONA y VENDEDOR, llenando `Resumen.Zonas`.
- La comisión de la zona y la general son la **suma** de las comisiones de los vendedores.

### Formato del listado

**Encabezado** (al comienzo de cada página; no cuenta como línea de detalle):

```go
// si la página es > 1, escribir antes "\f" (salto de página)
fmt.Sprintf("%-40s FECHA %s  PAGINA %3d", "LISTADO DE VENTAS POR ZONA Y VENDEDOR", fechaDDMMAAAA, pagina)
fmt.Sprintf("%-4s %-4s %5s %16s %14s", "ZONA", "VEND", "FACT", "TOTAL", "COMISION")
strings.Repeat("-", 47)
```

`fechaDDMMAAAA` es `fechaProceso` (AAAAMMDD) convertida a `DD/MM/AAAA`.

**Detalle** (cada línea termina en `"\n"`):

```go
// al terminar cada vendedor:
fmt.Sprintf("%-4s %-4s %5d %16s %14s", zona, vendedor, facturas, Importe(total), Importe(comision))
// al terminar cada zona:
fmt.Sprintf("%-9s %5d %16s %14s", "TOTAL "+zona, facturas, Importe(total), Importe(comision))
""   // línea en blanco
// al final:
fmt.Sprintf("%-9s %5d %16s %14s", "TOTAL", facturas, Importe(total), Importe(comision))
""
fmt.Sprintf("LEIDOS %d  VALIDOS %d  RECHAZADOS %d", leidos, validos, len(rechazados))
```

**Paginación:** cuando la página ya tiene `lineasPorPagina` líneas de detalle, antes de la
siguiente se imprime un nuevo encabezado. Si `lineasPorPagina <= 0`, no hay cortes de página.
Siempre se imprime al menos la página 1. `Resumen.Paginas` = cantidad de páginas.

## `Ejecutar(rutaEntrada, rutaListado string, lineasPorPagina int, fechaProceso string) (Resumen, error)`

Abre el archivo de entrada, crea el de listado, llama a `Procesar` y graba todo
(no olvidar `Flush`). Si la entrada no existe, devolver un error que envuelva el original
(`errors.Is(err, fs.ErrNotExist)` debe dar true).

## Puntaje

| Test | Puntos |
|---|---|
| `TestP10_ParsearVenta` | 10 |
| `TestP10_Comision` | 10 |
| `TestP20_Resumen` | 20 |
| `TestP20_ListadoSinPaginar` | 20 |
| `TestP15_Paginacion` | 15 |
| `TestP10_ControlDeSecuencia` | 10 |
| `TestP15_EjecutarConArchivos` | 15 |
