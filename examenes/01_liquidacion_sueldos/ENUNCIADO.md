# Examen 1 — Liquidación de sueldos

**Temas evaluados:** variables, control, decimales en centavos, structs, maps, errores.
**Tiempo sugerido:** 90 minutos. **Puntaje:** 100 puntos. **Aprobación:** 60 puntos.

Trabajás en `examen.go`. Los tipos y errores ya están en `tipos.go` (no los modifiques).
Corregí con:

```
go test ./examenes/01_liquidacion_sueldos/
go run ./cmd/progreso examenes        # muestra la nota
```

Cada test se llama `TestPxx_...`, donde `xx` son los puntos que vale.

---

## Reglas del negocio

Todos los importes son **int64 en centavos**. Cada concepto se redondea por separado
con **redondeo mitad hacia arriba** (como `COMPUTE ... ROUNDED`).

### 1. Sueldo básico por categoría

| Categoría | Básico         | En centavos |
|-----------|----------------|-------------|
| `A`       | 800.000,00     | 80000000    |
| `B`       | 600.000,00     | 60000000    |
| `C`       | 450.000,00     | 45000000    |

Cualquier otra categoría ⇒ `ErrCategoriaInvalida`.

### 2. Adicionales

- **Antigüedad:** 1% del básico por cada año de antigüedad.
- **Horas extra:** valor hora = básico / 200. Cada hora extra se paga al 150%.
  Fórmula: `básico × horas × 150 / (200 × 100)`.
- **Presentismo:** si `Presentismo` es true, 8,33% de (básico + antigüedad). Si no, 0.

**Bruto** = básico + antigüedad + horas extra + presentismo.

### 3. Descuentos (sobre el bruto)

| Concepto     | %   |
|--------------|-----|
| Jubilación   | 11% |
| Obra social  | 3%  |
| Ley 19.032   | 3%  |

**Neto** = bruto − jubilación − obra social − ley 19.032.

### 4. Validaciones (en este orden)

1. `Legajo <= 0` ⇒ `ErrLegajoInvalido`
2. `Antiguedad < 0` o `HorasExtra < 0` ⇒ `ErrDatoNegativo`
3. Categoría inexistente ⇒ `ErrCategoriaInvalida`

Con error se devuelve `Recibo{}` vacío.

---

## Funciones a implementar

| Función | Puntos | Descripción |
|---|---|---|
| `Redondear(num, den int64) int64` | 10 | `num/den` redondeado mitad hacia arriba (num ≥ 0, den > 0) |
| `BasicoCategoria(cat string) (int64, error)` | 10 | Tabla de la sección 1 |
| `Liquidar(e Empleado) (Recibo, error)` | 70 | Calcula el recibo completo (varios tests) |
| `LiquidarNomina(emps []Empleado) ([]Recibo, []int)` | 5 | Liquida todos; devuelve los recibos válidos y los **legajos** rechazados, en el orden de entrada |
| `TotalNetoPorCategoria(recibos []Recibo) map[string]int64` | 5 | Suma del neto por categoría |

## Ejemplo

Empleado categoría A, 5 años, 10 horas extra, con presentismo:

| Concepto | Cálculo | Centavos |
|---|---|---|
| Básico | | 80.000.000 |
| Antigüedad | 80.000.000 × 5% | 4.000.000 |
| Horas extra | 80.000.000 × 10 × 150 / 20.000 | 6.000.000 |
| Presentismo | 84.000.000 × 8,33% | 6.997.200 |
| **Bruto** | | **96.997.200** |
| Jubilación | 11% | 10.669.692 |
| Obra social | 3% | 2.909.916 |
| Ley 19.032 | 3% | 2.909.916 |
| **Neto** | | **80.507.676** |
