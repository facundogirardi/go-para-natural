# Go para programadores Natural / ADABAS

Curso práctico de Go con **más de 150 ejercicios** en 20 módulos y **6 exámenes con nota**,
pensado para quien programa en Natural con ADABAS. Cada tema se explica comparándolo con lo
que ya conocés: `DEFINE DATA`, `DECIDE`, `FOR`/`REPEAT`, `COMPRESS`/`SEPARATE`/`EXAMINE`,
work files, `AT BREAK`, `FIND`/`READ`/`HISTOGRAM`, `END TRANSACTION`, mapas, `CALLNAT`...

Tiene dos etapas:

- **Etapa 1 (módulos 01–14, exámenes 1–4):** el lenguaje y los procesos batch.
- **Etapa 2 (módulos 15–20, exámenes 5–6):** lo que se necesita para trabajar en un equipo Go:
  escribir tests, JSON/CSV, bases de datos SQL (desde ADABAS), fechas, programas ejecutables y
  APIs REST (el "online" de hoy).

La forma de trabajar es siempre la misma: **leés la teoría, codificás, corrés los tests,
corregís hasta que pasen.** Los tests son tu "corrida de prueba" automática.

## Objetivo

- Que alguien que programa en **Natural / ADABAS** pueda pasar a **Go** comparando cada tema con lo que ya conoce.
- Más de 150 ejercicios con tests automáticos y exámenes con nota: el avance se mide corriendo `go test`.

---

## 1. Preparar el entorno

1. Instalá Go (versión **1.26 o superior**): <https://go.dev/dl/>
   Verificá en una terminal: `go version`
2. Instalá **Visual Studio Code** y la extensión **Go** (de Go Team at Google).
   Cuando la extensión pida instalar herramientas (gopls, etc.), aceptá.
3. Abrí la carpeta del proyecto en VS Code.
4. Todos los comandos se ejecutan **desde la carpeta raíz del proyecto**
   (la que tiene el archivo `go.mod`).
5. La primera vez hace falta conexión a internet: Go descarga el driver de SQLite
   (`modernc.org/sqlite`, escrito en Go puro: no necesita instalar compiladores ni servidores
   de base de datos). La primera compilación de los módulos 17 y exámenes 5–6 tarda un poco más.

Probá que todo anda:

```
go run ./ejemplos/01_hola
go run ./cmd/progreso
```

---

## 2. Estructura del proyecto

Comparado con Natural: el proyecto es como una **biblioteca**, y cada carpeta es un grupo de
objetos (programas, subprogramas, LDAs) que se compilan juntos.

```
(raíz del proyecto)
├── README.md                  ← este archivo
├── go.mod                     ← "la biblioteca": nombre del módulo y dependencias
├── docs/
│   ├── COMO_FUNCIONA_GO.md    ← qué es Go, su filosofía y cómo funciona (leer primero)
│   └── GUIA_NATURAL_A_GO.md   ← equivalencias Natural/ADABAS → Go (para tener a mano)
├── ejemplos/
│   ├── 01_hola/               ← primer programa, comparado línea a línea con Natural
│   └── 02_batch_listado/      ← programa batch completo: lee un work file, valida, lista
├── ejercicios/
│   ├── 01_variables/          ← cada módulo tiene:
│   │   ├── doc.go             ←   TEORÍA: comparación Natural ↔ Go (leer primero)
│   │   ├── tipos.go           ←   tipos ya definidos, como una LDA (si el módulo los necesita)
│   │   ├── ejercicios.go      ←   ACÁ CODIFICÁS VOS (funciones con "TODO")
│   │   ├── ejercicios_test.go ←   los tests que validan tu código
│   │   └── solucion.go        ←   la solución (¡no mirar antes de intentar!)
│   ├── 02_control/
│   └── ...
├── examenes/
│   ├── 01_liquidacion_sueldos/  ← ENUNCIADO.md + examen.go + tests con puntaje
│   ├── 02_facturacion/
│   ├── 03_batch_bancario/
│   ├── 04_listado_ventas/
│   ├── 05_migracion_batch/
│   └── 06_servicio_rest/
└── cmd/progreso/              ← herramienta que muestra tu avance y tus notas
```

---

## 3. Cómo trabajar un módulo

> **Antes del primer módulo**, leé [docs/COMO_FUNCIONA_GO.md](docs/COMO_FUNCIONA_GO.md):
> de dónde viene Go, su filosofía y cómo funciona por dentro, comparado con Natural.
> Muchas cosas que al principio parecen raras (el `if err != nil`, que no haya `AT BREAK`,
> que el compilador no acepte variables sin usar) tienen ahí su explicación.

1. Abrí `ejercicios/NN_tema/doc.go` y leé la teoría.
2. Abrí `ejercicios.go`. Cada función tiene un comentario con el enunciado,
   el equivalente en Natural, ejemplos y pistas. Reemplazá el `// TODO` por tu código.
3. Corré los tests del módulo:

   ```
   go test ./ejercicios/01_variables/
   ```

   - `ok` → todos pasan. ¡Siguiente módulo!
   - `FAIL` → leé el mensaje: dice qué función, con qué datos, qué devolviste y qué se esperaba.

4. Para ver cada test por separado (como un `WRITE` de cada caso):

   ```
   go test -v ./ejercicios/01_variables/
   ```

5. Para correr **un solo test** (útil cuando estás con una función):

   ```
   go test -run TestFormatearN ./ejercicios/01_variables/
   ```

6. Mirá tu avance general:

   ```
   go run ./cmd/progreso
   go run ./cmd/progreso -v 04      ← detalle del módulo 04
   ```

> **Tip VS Code:** en los archivos `_test.go` aparece un link "run test" arriba de cada
> función de test. También podés poner breakpoints y depurar con "debug test"
> (mucho más cómodo que el `TEST` del editor de Natural).

---

## 4. Plan de estudio sugerido

| Semana | Módulos | Tema | Examen |
|---|---|---|---|
| 1 | `docs/COMO_FUNCIONA_GO.md`, 01, 02, 03 | Filosofía de Go, variables y formatos (A)/(N)/(P), IF/DECIDE/FOR/REPEAT, COMPRESS/SEPARATE/EXAMINE | |
| 2 | 04, 05, 06 | Importes y ROUNDED, arrays → slices (y campos MU/PE), LDAs y vistas → structs | **Examen 1** |
| 3 | 07, 08, 09 | Work files de ancho fijo, maps (tablas en memoria / descriptores), ON ERROR → error | |
| 4 | 10, 11 | Funciones, closures, interfaces, SORT | **Examen 2** |
| 5 | 12, 13 | **Corte de control sin AT BREAK y apareo**, concurrencia (bonus) | **Examen 3** |
| 6 | 14 | **Batch completo: work file → corte de control de 3 niveles → listado paginado + rechazos** | **Examen 4** |
| 7 | 15, 16 | **Escribir tus propios tests**, JSON y CSV | |
| 8 | 17, 18 | **De ADABAS a SQL** (FIND/READ/STORE/UPDATE/HISTOGRAM, transacciones), fechas | **Examen 5** |
| 9 | 19, 20 | Programa batch ejecutable con parámetros y condition codes, **API REST (el nuevo "online")** | **Examen 6 (final)** |

### Módulos

| # | Módulo | Qué se practica | Ejercicios |
|---|---|---|---|
| 01 | `01_variables` | tipos, `:=`, múltiples retornos, formatear campos (N) y (A) | 8 |
| 02 | `02_control` | `if`, `switch` (DECIDE), `for` (FOR, REPEAT, ESCAPE) | 10 |
| 03 | `03_cadenas` | `strings`, runes, SUBSTR, COMPRESS, SEPARATE, EXAMINE, IS (N) | 10 |
| 04 | `04_decimales` | dinero en centavos, COMPUTE ROUNDED, parseo y edición de importes (EM=) | 6 |
| 05 | `05_arreglos` | arrays, slices, `append` (EXPAND ARRAY), búsqueda, matrices | 10 |
| 06 | `06_estructuras` | `struct` (LDA, vista), métodos, punteros (vs. CALLNAT), trampa del `range` | 8 |
| 07 | `07_registros_fijos` | work files de ancho fijo, REDEFINE a mano, `bufio.Scanner`, `io.Reader/Writer` | 5 |
| 08 | `08_mapas` | `map` (tabla en memoria con clave), acumular por clave, orden de claves | 8 |
| 09 | `09_errores` | `error` en vez de ON ERROR, `errors.Is/As`, `%w`, operaciones atómicas | 7 |
| 10 | `10_funciones_interfaces` | funciones como valor (CALLNAT dinámico), closures, interfaces | 10 |
| 11 | `11_ordenamiento` | burbuja, `slices.SortFunc` (SORT BY), claves múltiples, apareo | 6 |
| 12 | `12_corte_control` | **corte de control sin AT BREAK, listado, apareo maestro/novedades** | 3 |
| 13 | `13_concurrencia` | goroutines, canales, `sync.Mutex` (record hold), pool de workers | 3 |
| 14 | `14_batch_completo` | **work files reales, READ WORK FILE ONCE, rechazos, corte de 3 niveles, AT TOP OF PAGE a mano** | 5 |
| 15 | `15_tests_propios` | **escribir tests en tabla**, casos borde; se corrige con *mutantes* | 3 |
| 16 | `16_json_csv` | `encoding/json` (tags), `encoding/csv`, migrar work file → JSON | 7 |
| 17 | `17_base_datos` | `database/sql` + SQLite: STORE/FIND/UPDATE/DELETE, END TRANSACTION, HISTOGRAM | 9 |
| 18 | `18_fechas` | `time.Time` (formato D), máscaras EM=, fin de mes, días hábiles, vencimientos | 10 |
| 19 | `19_programa_cli` | `go build` (STOW), parámetros (CMSYNIN), stdout (CMPRINT), TERMINATE n | 2 |
| 20 | `20_api_rest` | `net/http`: mapas → JSON, REINPUT → códigos de estado, `httptest` | 8 |

### Exámenes

Cada examen tiene un `ENUNCIADO.md` con las reglas de negocio. Los tests se llaman
`TestPxx_...` donde `xx` son los puntos. Se aprueba con **60/100**.

| Examen | Tema | Tiempo sugerido |
|---|---|---|
| `01_liquidacion_sueldos` | básico, antigüedad, horas extra, presentismo, descuentos | 1:30 h |
| `02_facturacion` | validar y procesar un archivo `;`-delimitado, totales, duplicados, ranking | 2 h |
| `03_batch_bancario` | actualización de maestro con apareo, varias novedades por cuenta, listado | 3 h |
| `04_listado_ventas` | leer un work file de ventas, corte por zona y vendedor, comisiones, listado paginado | 3 h |
| `05_migracion_batch` | descarga de ADABAS en ancho fijo + novedades CSV → SQLite con transacciones → reporte por sucursal | 3 h |
| `06_servicio_rest` | el "online" de cuentas como API REST sobre SQLite + tests propios verificados con mutantes | 4 h |

```
go test ./examenes/01_liquidacion_sueldos/
go run ./cmd/progreso examenes
```

---

## 5. Lo que más cuesta viniendo de Natural

### Cosas que Natural hacía solo y en Go se programan

| En Natural... | En Go... | Dónde se ve |
|---|---|---|
| `AT BREAK OF` / `OLD()` / `SUM()` arman el corte de control | se escribe a mano con bucles anidados | módulo 12 |
| `READ WORK FILE` te da un registro por vuelta | se usa **lectura anticipada** (como `READ WORK FILE ONCE`) para poder cortar | módulo 14 |
| `FORMAT PS=` / `AT TOP OF PAGE` / `*PAGE-NUMBER` paginan solos | el encabezado y el salto de página se programan | módulo 14 |
| `MOVE EDITED ... (EM=...)` edita importes y fechas | `fmt.Sprintf`, `t.Format(...)` y funciones propias | módulos 04 y 18 |
| `REDEFINE` separa los campos de un registro | se corta el texto por posición y se convierte | módulo 07 |
| `READ ... BY descriptor` devuelve ordenado | un `map` no tiene orden: hay que ordenar las claves | módulos 08 y 11 |
| `FIND` / `READ` recorren registros uno por uno | SQL: se pide un conjunto de filas con `SELECT ... WHERE` | módulo 17 |
| `INPUT USING MAP` / `REINPUT` conversan con la terminal | un handler HTTP recibe un pedido, responde y termina | módulo 20 |

### Diferencias de lenguaje

1. **Índices desde 0.** `#T(1)` de Natural es `t[0]` en Go. `SUBSTR(#X, 3, 4)` es `x[2:6]`.
2. **Parámetros por valor.** `CALLNAT` pasa por referencia; Go pasa una copia. Para modificar,
   se devuelve el resultado con `return` o se usa un puntero `*` (módulos 01 y 06).
3. **Usar `float64` para plata.** Nunca. Es como usar un `(F8)`: usá `int64` en centavos (módulo 04).
4. **La división entera trunca.** `7/2 == 3`. Para `ROUNDED` hay que programarlo.
5. **No hay `ON ERROR`.** Toda función que devuelve `error` hay que chequearla
   inmediatamente: `if err != nil { ... }` (módulo 09).
6. **Los strings no tienen largo fijo.** Un `(A20)` siempre ocupa 20; un string de Go mide lo
   que mide. Al leer un work file, sacá el relleno con `strings.TrimSpace`.
7. **Escribir en un map nil.** `var m map[string]int` no está creado: usá `make(...)`.
8. **Modificar la copia en un `range`.** `for _, e := range lista { e.X = 1 }` no cambia la lista.
9. **`append` sin reasignar.** Siempre `s = append(s, x)` (como `EXPAND ARRAY` + asignar).
10. **Variables declaradas y no usadas.** Go no compila si sobra una variable o un import.
    Es a propósito: usá `_` para descartar un valor.

Cada `doc.go` tiene su tabla "De Natural a Go"; la guía completa está en
[docs/GUIA_NATURAL_A_GO.md](docs/GUIA_NATURAL_A_GO.md).

---

## 6. Para instructores

Las soluciones están en los archivos `solucion.go`, que sólo se compilan con el build tag
`solucion`. Para verificar que todo el material es correcto:

```
go test -tags solucion ./...
go run ./cmd/progreso -solucion
```

Para entregar el curso **sin soluciones**, basta con borrar los `solucion.go`:

```
# PowerShell
Get-ChildItem -Recurse -Filter solucion.go | Remove-Item
# bash
find . -name solucion.go -delete
```

Los listados esperados del módulo 14 y del examen 4 están en `testdata/`. Si cambiás el formato,
regeneralos desde la solución:

```
go test -tags solucion ./ejercicios/14_batch_completo/ -actualizar
go test -tags solucion ./examenes/04_listado_ventas/ -actualizar
```

Los programas de los módulos 19 y 20 se pueden ejecutar:

```
go build -o convertir.exe ./ejercicios/19_programa_cli/cmd/convertir
go run ./ejercicios/20_api_rest/cmd/servidor
```

Para agregar un ejercicio: escribí la función en `ejercicios.go` (con `//go:build !solucion`),
su solución en `solucion.go` (con `//go:build solucion`) y el test en `ejercicios_test.go`.
Si el esqueleto vacío ya pasa un test, combinalo con otro caso para que el avance
arranque en cero.

> Nota: VS Code puede mostrar un aviso en `solucion.go` porque está excluido por el build tag.
> Es normal.

## Flujo de trabajo con Git

- `main` es la rama estable: siempre compila y pasa los tests.
- Cada cambio se hace en una rama corta que sale de `main`, con un prefijo según el tipo: `feat/`, `fix/`, `docs/` o `chore/`.
- Los commits son chicos y describen qué cambia y por qué (por ejemplo, `fix: redondeo de importes negativos`).
- Se abre un Pull Request contra `main`. GitHub Actions corre `gofmt`, `go vet` y los tests con las soluciones de referencia (`-tags solucion`). Se mergea solo con el CI en verde.

```bash
git switch main && git pull
git switch -c feat/mi-cambio
# cambios + tests; antes de subir, lo mismo que corre el CI:
gofmt -l .
go vet -tags solucion ./...
go test -race -tags solucion ./...
git add -A && git commit -m "feat: descripción del cambio"
git push -u origin feat/mi-cambio
gh pr create --fill
```

<!-- portfolio:start -->

---

### Más proyectos

Este repo forma parte de mi portfolio de **Go, Cloud (GCP), Python e IA aplicada a la modernización mainframe**.

| Proyecto | Qué hace | Stack |
|---|---|---|
| [legacy2go-ai](https://github.com/facundogirardi/legacy2go-ai) | Traduce Natural, COBOL y JCL a Go idiomático usando Claude | Go · IA |
| [mainframe-mcp](https://github.com/facundogirardi/mainframe-mcp) | Servidor MCP para que agentes de IA analicen JCL de z/OS | Python · MCP |
| [recordlayout-web](https://github.com/facundogirardi/recordlayout-web) | Diseños de registro COBOL/Natural en la web ([demo](https://recordlayout-web-copognmqpa-uc.a.run.app/#ejemplo=MOVIM.cbl)) | Go · TypeScript · Cloud Run |
| [recordlayout](https://github.com/facundogirardi/recordlayout) | CLI de diseños de registro a JSON/CSV con totales | Go |
| [gcp-mainframe-ingest](https://github.com/facundogirardi/gcp-mainframe-ingest) | Pipeline serverless GCS → Eventarc → Cloud Run → BigQuery con Terraform | Go · GCP |
| [go-scraper](https://github.com/facundogirardi/go-scraper) | Crawler concurrente con CLI y versión web en tiempo real ([demo](https://go-scraper-web-copognmqpa-uc.a.run.app)) | Go · TypeScript · Cloud Run |
| [mfconv](https://github.com/facundogirardi/mfconv) | Conversor de archivos mainframe (EBCDIC, COMP-3) a CSV/JSONL | Rust |

[Perfil de GitHub](https://github.com/facundogirardi) · [CV](https://storage.googleapis.com/cv-facundo-2026/CV-Facundo-Girardi.pdf) · [LinkedIn](https://www.linkedin.com/in/facundo-girardi/)
<!-- portfolio:end -->
