# Examen 3 — Proceso batch bancario: actualización de maestro

**Temas evaluados:** apareo (balance line), control de secuencia, structs, slices,
errores, estadísticas, listado con formato.
**Tiempo sugerido:** 3 horas. **Puntaje:** 100 puntos. **Aprobación:** 60 puntos.

Trabajás en `examen.go`. Los tipos, errores y la función `Importe()` están en `tipos.go`.

```
go test ./examenes/03_batch_bancario/
go run ./cmd/progreso examenes
```

---

## Entradas

**Maestro de cuentas** (`[]Cuenta`): ordenado por `Numero` en forma **estrictamente
ascendente** (sin repetidos).

**Novedades del día** (`[]Novedad`): ordenadas por `Numero` en forma **ascendente**
(puede haber **varias novedades para la misma cuenta**; se aplican en el orden en que vienen).

| Tipo | Significado | Regla |
|---|---|---|
| `'A'` | Alta | La cuenta no debe existir (`ErrCuentaExistente`). `Importe` ≥ 0 es el saldo inicial (si es negativo: `ErrImporteInvalido`). Se toma `Titular` de la novedad. |
| `'B'` | Baja | La cuenta debe existir (`ErrCuentaInexistente`) y tener saldo 0 (`ErrBajaConSaldo`). |
| `'D'` | Depósito | La cuenta debe existir. `Importe` > 0 (`ErrImporteInvalido`). |
| `'E'` | Extracción | La cuenta debe existir. `Importe` > 0. Saldo suficiente (`ErrSaldoInsuficiente`). |
| otro | — | `ErrTipoInvalido` |

Orden de validación: primero el tipo, luego existencia/inexistencia de la cuenta, luego el importe, luego el saldo.

Una novedad rechazada **no modifica nada**: se agrega un `Rechazo{Numero, Tipo, Err}` y se sigue.

**Importante:** las novedades de una misma cuenta se aplican en secuencia sobre el estado
que va quedando. Ejemplos dentro de la misma corrida:

- `A` y luego `D` sobre la misma cuenta nueva ⇒ válido.
- `E` (deja saldo 0) y luego `B` ⇒ válido.
- `B` y luego `D` ⇒ el depósito se rechaza con `ErrCuentaInexistente`.
- `B` y luego `A` ⇒ la cuenta se vuelve a crear (válido).

## `Procesar(maestro []Cuenta, novedades []Novedad) (Resultado, error)`

1. **Control de secuencia** antes de procesar: si el maestro no es estrictamente ascendente
   o las novedades no son ascendentes, devolver `Resultado{}` y un error que envuelva
   `ErrFueraDeSecuencia`.
2. Generar el **nuevo maestro** (ordenado) aplicando las novedades. Se espera el algoritmo de
   apareo: recorrer ambos slices a la vez con dos índices.
3. `Estadisticas`: cantidad de altas, bajas, depósitos y extracciones **aplicadas**, y cantidad
   de rechazos.
4. `Rechazos` en el orden en que ocurrieron.

## `GenerarListado(r Resultado) string`

Una línea por cuenta del nuevo maestro y dos de totales:

```go
fmt.Sprintf("%-10s %-20.20s %14s\n", c.Numero, c.Titular, Importe(c.Saldo))
// ... al final:
fmt.Sprintf("CUENTAS: %d\n", cantidad)
fmt.Sprintf("SALDO TOTAL: %s\n", Importe(sumaDeSaldos))
```

## Puntaje

| Test | Puntos |
|---|---|
| `TestP10_ControlDeSecuencia` | 10 |
| `TestP10_SinNovedades` | 10 |
| `TestP15_Altas` | 15 |
| `TestP15_Bajas` | 15 |
| `TestP15_DepositosYExtracciones` | 15 |
| `TestP15_VariasNovedadesMismaCuenta` | 15 |
| `TestP10_Estadisticas` | 10 |
| `TestP10_Listado` | 10 |
