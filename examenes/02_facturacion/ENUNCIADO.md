# Examen 2 — Procesamiento de un archivo de facturación

**Temas evaluados:** strings, validación, parseo de importes, lectura con `io.Reader`,
maps, ordenamiento, errores con `errors.Is`.
**Tiempo sugerido:** 2 horas. **Puntaje:** 100 puntos. **Aprobación:** 60 puntos.

Trabajás en `examen.go`. Los tipos y errores están en `tipos.go`.

```
go test ./examenes/02_facturacion/
go run ./cmd/progreso examenes
```

---

## Formato del archivo de entrada

Archivo de texto, un registro por línea, campos separados por `;`:

```
NUMERO;CLIENTE;FECHA;IMPORTE
A0001-00000123;ACME SA;20261105;15000.50
```

- Las **líneas vacías** (o sólo con espacios) y las que empiezan con `#` (comentarios) se ignoran.
- Cada campo se toma **sin espacios** alrededor (`strings.TrimSpace`).

## Validaciones de `ParsearLinea` (en este orden)

| # | Regla | Error |
|---|---|---|
| 1 | Debe haber exactamente 4 campos | `ErrCantidadCampos` |
| 2 | NUMERO con formato `X9999-99999999`: 14 caracteres, primera letra `A`, `B` o `C`, 4 dígitos, guión, 8 dígitos | `ErrNumeroInvalido` |
| 3 | CLIENTE no vacío | `ErrClienteVacio` |
| 4 | FECHA `AAAAMMDD` y que sea una fecha real (pista: `time.Parse("20060102", f)`) | `ErrFechaInvalida` |
| 5 | IMPORTE: dígitos, opcionalmente `.` y 1 o 2 decimales, **mayor a cero**, sin signo | `ErrImporteInvalido` |

Si hay error se devuelve `Factura{}` y el error (puede ir envuelto con `%w`).

## `ProcesarArchivo(r io.Reader) (Resumen, error)`

Lee todas las líneas y arma un `Resumen`:

- `Validas`: cantidad de facturas aceptadas.
- `Rechazos`: un `Rechazo{Linea, Err}` por cada línea inválida. `Linea` es el número de
  línea **física** del archivo (empezando en 1, contando también vacías y comentarios).
- Si un NUMERO de factura **ya fue aceptado antes**, la línea se rechaza con `ErrDuplicada`.
- `TotalPorCliente`: suma de importes por cliente (sólo válidas).
- `TotalPorMes`: suma por mes con clave `AAAAMM` (sólo válidas).
- `TotalGeneral`: suma de todas las válidas.
- Los maps deben estar creados aunque no haya facturas.
- El `error` de retorno es sólo para errores de lectura.

## `TopClientes(totales map[string]int64, n int) []string`

Los `n` clientes con mayor total, de mayor a menor. Empate: orden alfabético.
Si `n` es mayor que la cantidad de clientes, devolver todos.

## Puntaje

| Test | Puntos |
|---|---|
| `TestP10_ParsearImporte` | 10 |
| `TestP15_ParsearLineaValida` | 15 |
| `TestP20_ParsearLineaInvalida` | 20 |
| `TestP20_ProcesarArchivoTotales` | 20 |
| `TestP15_ProcesarArchivoRechazos` | 15 |
| `TestP10_Duplicadas` | 10 |
| `TestP10_TopClientes` | 10 |
