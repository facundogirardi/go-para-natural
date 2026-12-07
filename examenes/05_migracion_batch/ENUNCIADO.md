# Examen 5 — Migración de un batch: archivo → base de datos → reporte

**Temas evaluados:** registros de ancho fijo, CSV, `database/sql`, transacciones,
`GROUP BY`, archivos reales, errores.
**Tiempo sugerido:** 3 horas. **Puntaje:** 100 puntos. **Aprobación:** 60 puntos.

Contexto: se migra a una base SQL un proceso que hoy corre en Natural/ADABAS. El maestro de
cuentas llega en un work file de ancho fijo (como el que genera un programa Natural con
`READ CUENTAS PHYSICAL` + `WRITE WORK FILE`), las novedades del día en CSV, y al final se
emite un reporte por sucursal (lo que antes era un `HISTOGRAM` o un `AT BREAK`).

Trabajás en `examen.go`. En `tipos.go` están los tipos, los errores, el esquema SQL,
`AbrirBase` e `Importe`.

```
go test ./examenes/05_migracion_batch/
go run ./cmd/progreso examenes
```

---

## 1. `ParsearCuenta(linea string) (Cuenta, error)` — 10 puntos

| Campo | Posiciones | Formato Natural |
|---|---|---|
| NUMERO | 1 – 8 | (A8) |
| TITULAR | 9 – 28 | (A20) |
| SUCURSAL | 29 – 31 | (A3) |
| SALDO | 32 – 43 | signo (A1) `+`/`-` y (N9.2): 11 dígitos, en centavos |

Largo: **43**. Los campos de texto se guardan sin espacios a la derecha.
Cualquier problema (largo, NUMERO/TITULAR/SUCURSAL en blanco, signo o dígitos inválidos)
⇒ error que envuelva `ErrRegistroInvalido`.

## 2. `CargarMaestro(db *sql.DB, r io.Reader) (Carga, error)` — 20 puntos

1. Ejecutar `Esquema` (crea las tablas si no existen).
2. Leer el archivo. Las líneas vacías se ignoran. Las inválidas y las cuentas **ya existentes**
   (repetidas en el archivo o ya presentes en la base) se rechazan: su **número de línea
   física** va a `Carga.Rechazados`.
3. Todas las altas se hacen en **una sola transacción**. Si ocurre un error de base de datos
   o de lectura, se hace rollback y se devuelve `(Carga{}, err)`.
4. `Carga.Cargados` = cantidad de cuentas insertadas.

## 3. `AplicarNovedades(db *sql.DB, r io.Reader) (Aplicacion, error)` — 30 puntos

Archivo de texto con encabezado y separador `;`:

```
numero;tipo;importe
00001001;D;1500.00
00001002;E;20.50
```

- La primera línea es el encabezado (se ignora). Líneas vacías: se ignoran.
- `tipo`: `D` (depósito) o `E` (extracción). `importe`: con punto y **exactamente 2 decimales**, mayor a cero.
- Formato inválido (cantidad de campos, tipo, importe) ⇒ `ErrRegistroInvalido`.
- Cuenta inexistente ⇒ `ErrCuentaInexistente`. Extracción mayor al saldo ⇒ `ErrSaldoInsuficiente`.
- Cada novedad válida se aplica en **su propia transacción**: actualiza el saldo e inserta en
  `movimientos (numero, tipo, importe)` con el importe **positivo** para `D` y **negativo** para `E`.
- Cada novedad rechazada agrega `Rechazo{Linea, Err}` (línea física) y no modifica nada.
- `Aplicacion.Aplicadas` = cantidad de novedades aplicadas.

## 4. `GenerarReporte(db *sql.DB, w io.Writer) error` — 20 puntos

Saldos por sucursal (ordenado por sucursal), con estas líneas exactas:

```go
"REPORTE DE SALDOS POR SUCURSAL\n"
fmt.Sprintf("%-4s %7s %16s\n", "SUC", "CUENTAS", "SALDO")
// una por sucursal:
fmt.Sprintf("%-4s %7d %16s\n", sucursal, cantidad, Importe(saldo))
// total:
fmt.Sprintf("%-4s %7d %16s\n", "TOT", totalCuentas, Importe(totalSaldo))
```

Pista: `SELECT sucursal, COUNT(*), SUM(saldo) FROM cuentas GROUP BY sucursal ORDER BY sucursal`.

## 5. `Ejecutar(rutaMaestro, rutaNovedades, rutaBase, rutaReporte string) (Carga, Aplicacion, error)` — 20 puntos

El proceso completo: abre la base con `AbrirBase(rutaBase)`, carga el maestro, aplica las
novedades y graba el reporte en `rutaReporte`. Cualquier archivo inexistente o error ⇒ devolver
el error (envuelto con `%w`).

## Puntaje

| Test | Puntos |
|---|---|
| `TestP10_ParsearCuenta` | 10 |
| `TestP20_CargarMaestro` | 20 |
| `TestP15_AplicarNovedades` | 15 |
| `TestP15_NovedadesRechazadas` | 15 |
| `TestP20_GenerarReporte` | 20 |
| `TestP20_Ejecutar` | 20 |
