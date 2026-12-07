# Examen 6 (final) — Servicio REST de cuentas con base de datos y tests propios

**Temas evaluados:** `database/sql` con transacciones, `net/http`, JSON, códigos de estado,
manejo de errores y **escribir tus propios tests** (verificados con mutantes).
**Tiempo sugerido:** 4 horas. **Puntaje:** 100 puntos. **Aprobación:** 60 puntos.

Es el equivalente moderno de una transacción online de consulta y movimientos de cuentas:
un servicio HTTP que guarda todo en SQLite.

Trabajás en `examen.go`. En `tipos.go` están los tipos, errores, `Esquema`, `AbrirBase`,
`Reportero` y `ValidarMovimiento` (ya implementada).

```
go test ./examenes/06_servicio_rest/
go run ./cmd/progreso examenes
```

---

## Parte A — Almacén en SQLite (45 puntos)

| Método | Regla |
|---|---|
| `NuevoAlmacenSQLite(db) (*AlmacenSQLite, error)` | Ejecuta `Esquema` y devuelve el almacén. |
| `Alta(c Cuenta) error` | Número o titular en blanco, o saldo negativo ⇒ `ErrDatosInvalidos`. Ya existe ⇒ `ErrCuentaExistente`. |
| `Buscar(numero) (Cuenta, error)` | No existe ⇒ `ErrCuentaInexistente`. |
| `Mover(numero string, p PedidoMovimiento) (Cuenta, error)` | 1) `ValidarMovimiento(p)`; si falla, devolver ese error. 2) En **una transacción**: cuenta inexistente ⇒ `ErrCuentaInexistente`; extracción (`E`) mayor al saldo ⇒ `ErrSaldoInsuficiente`; actualizar el saldo e insertar el movimiento con importe **positivo** para `D` y **negativo** para `E`. 3) Devolver la cuenta actualizada. |
| `Movimientos(numero) ([]Movimiento, error)` | Cuenta inexistente ⇒ `ErrCuentaInexistente`. Si no, los movimientos ordenados por `id` (slice vacío, no nil, si no hay). |

## Parte B — API HTTP (40 puntos)

`(s *Servidor) Rutas() http.Handler` con:

| Ruta | Éxito | Cuerpo de respuesta |
|---|---|---|
| `GET /cuentas/{numero}` | 200 | la `Cuenta` |
| `POST /cuentas` (cuerpo: `Cuenta`) | 201 | la `Cuenta` creada |
| `POST /cuentas/{numero}/movimientos` (cuerpo: `PedidoMovimiento`) | 201 | la `Cuenta` actualizada |
| `GET /cuentas/{numero}/movimientos` | 200 | array de `Movimiento` |

Todas las respuestas llevan `Content-Type: application/json`. Errores con cuerpo
`{"error": "<mensaje>"}`:

| Error | Código | Mensaje |
|---|---|---|
| JSON inválido en el pedido, `ErrDatosInvalidos` | 400 | `err.Error()` |
| `ErrCuentaInexistente` | 404 | `err.Error()` |
| `ErrCuentaExistente` | 409 | `err.Error()` |
| `ErrSaldoInsuficiente` | 422 | `err.Error()` |
| cualquier otro | 500 | `"error interno"` |

Para el JSON inválido usá `fmt.Errorf("%w: json inválido", ErrDatosInvalidos)` (o similar).

## Parte C — Tus tests (15 puntos)

`ValidarMovimiento` ya está escrita en `tipos.go`. Leé su especificación y escribí
`VerificarValidarMovimiento(t Reportero, f func(PedidoMovimiento) error)`: una tabla de casos
que reporte con `t.Errorf` cada vez que `f` acepte algo inválido o rechace algo válido.
Se corrige igual que en el módulo 15: tu verificación no debe fallar con la función correcta
y debe detectar todos los mutantes.

## Puntaje

| Test | Puntos |
|---|---|
| `TestP15_AlmacenAltaBuscar` | 15 |
| `TestP20_AlmacenMover` | 20 |
| `TestP10_AlmacenMovimientos` | 10 |
| `TestP15_APICuentas` | 15 |
| `TestP20_APIMovimientos` | 20 |
| `TestP05_APIErrorInterno` | 5 |
| `TestP15_VerificarValidarMovimiento` | 15 |

## Para probarlo en vivo (opcional)

Podés escribir tu propio `main` en una carpeta nueva que abra la base, cree el servidor y
llame a `http.ListenAndServe("localhost:8080", srv.Rutas())`, como en el módulo 20.
