# Cómo funciona Go y cuál es su filosofía

> Leelo antes de empezar el módulo 01, y volvé a leerlo cuando termines la etapa 1:
> muchas cosas que al principio parecen "raras" de Go tienen una razón, y la razón está acá.

---

## 1. De dónde viene Go

Go nació en **Google en 2007**. Lo diseñaron Robert Griesemer, Rob Pike y Ken Thompson
(este último, uno de los creadores de Unix y del lenguaje C). Se presentó en 2009 y la
versión **1.0 salió en 2012**.

El problema que querían resolver no era académico, era muy parecido a los problemas de un
centro de cómputos grande:

- Programas **enormes**, mantenidos durante años por **muchas personas** que entran y salen.
- Compilaciones que tardaban **horas** (en C++).
- Código difícil de leer, porque cada programador usaba "su" estilo y sus trucos.
- Servidores que tenían que atender **miles de pedidos a la vez**.

La respuesta fue un lenguaje deliberadamente **chico, simple y aburrido**, que compila
rápido, que se lee igual sin importar quién lo escribió y que trae la concurrencia de fábrica.

Hoy Go se usa sobre todo para **servicios y APIs** (el "online" de hoy), **programas de línea
de comandos** (el "batch" de hoy) e **infraestructura**: Docker, Kubernetes, Terraform y
Prometheus están escritos en Go. En muchas empresas es el lenguaje con el que se construyen
los servicios que reemplazan o rodean a las transacciones del mainframe.

---

## 2. La filosofía, en pocas ideas

### 2.1 Simplicidad: pocas formas de hacer cada cosa

Go tiene **25 palabras reservadas** y una especificación que se lee en una tarde.
A propósito, **no tiene** muchas cosas que otros lenguajes sí tienen:

| No tiene... | En su lugar... | Por qué |
|---|---|---|
| `while`, `do-until`, `repeat` | un solo bucle: `for` | una sola forma de escribir un bucle |
| clases y herencia | `struct` + métodos + interfaces | componer piezas chicas en vez de jerarquías |
| excepciones (`try/catch`) | el error es un valor que se devuelve | el error se ve en el código, no "salta" |
| operador ternario `a ? b : c` | un `if` | se lee mejor |
| parámetros opcionales, sobrecarga | funciones con nombres distintos | lo que hace una llamada es obvio |
| macros, magia en tiempo de compilación | código explícito | lo que ves es lo que se ejecuta |

Para un programador Natural esto es una buena noticia: Go se parece más a un lenguaje
"de oficio" como Natural que a los lenguajes llenos de abstracciones. **El código Go se lee de
arriba hacia abajo, como un programa Natural**: no hay que adivinar qué hace por detrás.

### 2.2 Legibilidad: el código se lee mucho más de lo que se escribe

Un programa se escribe una vez y se lee (y se corrige) cien veces, durante años, por otras
personas. Go optimiza para **el que lee**, no para el que escribe:

- **Un solo formato**, obligatorio de hecho: `gofmt` acomoda sangrías, espacios y llaves.
  En un equipo Go nadie discute estilo, porque todo el código del mundo está formateado igual.
  (VS Code lo hace solo al guardar.)
- **Nombres cortos en contextos cortos** (`i`, `c`, `err`) y **nombres descriptivos en lo
  que se exporta** (`CalcularDescuento`, `ErrSaldoInsuficiente`).
- **Mayúscula = público, minúscula = privado.** No hace falta buscar en otro lado si algo se
  puede usar desde afuera: lo dice el nombre.
- **El compilador no acepta variables ni imports sin usar.** Molesta al principio; a cambio,
  no hay código muerto.

> "Clear is better than clever" — *claro es mejor que ingenioso.* (proverbio de Go)

### 2.3 Lo explícito es mejor que lo implícito

Natural hace muchas cosas por vos: `AT BREAK` corta solo, `AT TOP OF PAGE` pagina solo,
`ON ERROR` atrapa todo, `REDEFINE` separa campos solo. Go hace muy pocas cosas por vos, y
eso es a propósito: **todo lo que pasa está escrito**.

- Los errores se revisan **en la línea siguiente** a donde pueden ocurrir.
- Las conversiones de tipo se escriben: `int64(x)`. No hay conversiones automáticas.
- Si una función modifica algo, se ve en su firma (recibe un puntero `*`).

Es más código, pero cuando algo falla, sabés exactamente dónde mirar.

### 2.4 Los errores son valores

En Go un error no es un evento especial: es un **valor** que una función devuelve, igual que
devuelve un resultado.

```go
cuenta, err := buscar(numero)
if err != nil {
    return fmt.Errorf("buscar cuenta %s: %w", numero, err)
}
```

Como es un valor, se puede comparar (`errors.Is`), guardar, contar, agregarle contexto o
grabarlo en un archivo de rechazos. El patrón `if err != nil` aparece todo el tiempo y está
bien que así sea: **el camino del error es tan importante como el camino feliz**.

> "Errors are values" / "Don't just check errors, handle them gracefully"

### 2.5 El valor cero tiene que ser útil

Toda variable en Go nace inicializada en su **valor cero**: `0`, `""`, `false`, `nil`.
No existe la "basura" en memoria. Se intenta que ese valor cero ya sirva:

```go
var total int64        // ya vale 0: se puede sumar directamente
var b strings.Builder  // ya está listo para usar
var mu sync.Mutex      // ya está "desbloqueado"
```

Es como si cada `DEFINE DATA` hiciera un `RESET` automático.

> "Make the zero value useful"

### 2.6 Composición en vez de herencia

Go no tiene clases. Tiene **structs** (datos), **métodos** (funciones pegadas a un tipo) e
**interfaces** (contratos). Las piezas grandes se arman juntando piezas chicas.

Las interfaces de Go se cumplen **automáticamente**: si un tipo tiene los métodos que pide la
interface, la cumple, sin declararlo. Por eso las interfaces de Go suelen ser **chiquitas**
(uno o dos métodos), como `io.Reader` (cualquier cosa de la que se pueda leer) o
`io.Writer` (cualquier cosa en la que se pueda escribir). Gracias a eso, la misma función que
graba un listado sirve para un archivo, para la pantalla o para un test, sin cambiar nada.

> "The bigger the interface, the weaker the abstraction" — *cuanto más grande la interface,
> más débil la abstracción.*

### 2.7 Concurrencia de fábrica

Go se pensó para servidores que atienden muchos pedidos a la vez. Por eso trae en el
lenguaje:

- **goroutines**: funciones que corren al mismo tiempo (`go procesar(x)`). Son muy livianas:
  un programa puede tener cientos de miles.
- **canales**: "colas" para pasar datos de una goroutine a otra.

La idea central es pasarse los datos en vez de pelearse por ellos:

> "Don't communicate by sharing memory; share memory by communicating" — *no te comuniques
> compartiendo memoria; compartí memoria comunicándote.*

Y una aclaración que hacen siempre: **concurrencia no es paralelismo**. Concurrencia es cómo
organizás el programa (muchas tareas que avanzan independientes); paralelismo es que corran
literalmente al mismo tiempo en varios procesadores. Go te da lo primero y, si hay varios
procesadores, aprovecha lo segundo solo.

### 2.8 Pocas dependencias, biblioteca estándar grande

Go trae "de fábrica" casi todo lo que necesita un sistema de gestión: archivos, textos,
fechas, JSON, CSV, HTTP (cliente y servidor), bases de datos, tests, criptografía. En este
curso, la **única** librería externa es el driver de SQLite.

> "A little copying is better than a little dependency" — *un poco de copia es mejor que una
> pequeña dependencia.*

### 2.9 Estabilidad: la promesa de compatibilidad

Desde la versión 1.0, Go promete que **un programa que compila hoy va a seguir compilando y
funcionando con las versiones futuras de Go 1**. Es la misma estabilidad a la que está
acostumbrado el mainframe: un programa de hace diez años sigue andando.

---

## 3. Cómo funciona por dentro (lo que necesitás saber)

### 3.1 Compila a un ejecutable nativo e independiente

```
fuente .go  ──go build──▶  programa.exe  ──▶  se ejecuta directo en la máquina
```

Comparado con Natural:

| Natural | Go |
|---|---|
| `STOW` / `CATALOG` genera un objeto catalogado | `go build` genera un ejecutable (`.exe` en Windows) |
| el objeto se guarda en la biblioteca (FUSER) | el ejecutable es un archivo común |
| lo ejecuta el **núcleo de Natural**, que tiene que estar instalado | se ejecuta **solo**: no necesita nada instalado |
| corre donde corre Natural | se compila para Windows, Linux o Mac, incluso desde otra máquina |

El ejecutable de Go lleva **todo adentro**: tu código, las librerías y el *runtime* de Go
(ver 3.3). Por eso "instalar" un programa Go es copiar un archivo.

La compilación es **muy rápida**: segundos para proyectos grandes. `go run` compila y ejecuta
en un paso, así que se siente casi como un lenguaje interpretado.

### 3.2 Tipado estático y fuerte

Cada variable tiene un tipo fijo, y el compilador verifica todo **antes** de ejecutar:

- No se puede sumar un `int` con un `string`, ni un `int` con un `int64`, sin convertir.
- Si llamás a una función con los parámetros equivocados, no compila.
- Si un tipo no cumple una interface que se le pide, no compila.

Muchos errores que en Natural aparecerían en ejecución (un `NAT` en la corrida), en Go
aparecen al compilar. **Si compila, ya hay muchos errores que no puede tener.**

### 3.3 El runtime: lo que va "escondido" en el ejecutable

Todo programa Go lleva un pequeño *runtime* (como un núcleo mínimo) con dos piezas
importantes:

**El recolector de basura (garbage collector).** En Go no se libera memoria a mano. Cuando un
dato ya no lo usa nadie, el runtime lo libera solo, en paralelo con tu programa y con pausas
muy cortas. Para vos es parecido a Natural: declarás y usás, no te ocupás de la memoria.

**El planificador de goroutines (scheduler).** Reparte las goroutines entre los procesadores
disponibles. Una goroutine arranca usando muy poca memoria y crece si lo necesita; cuando
espera (un archivo, la red, una base de datos), el planificador pone a trabajar a otra. Es lo
que permite que un servidor Go atienda miles de pedidos con pocos recursos.

### 3.4 Valores, copias y punteros

En Go **todo se pasa por valor**: al llamar a una función o asignar, se copia el dato.

- Un `int`, un `string` o un `struct` se copian enteros.
- Para que una función modifique el dato original, se le pasa un **puntero** (`*Cuenta`),
  que es "la dirección" del dato. Es lo que en Natural hace `CALLNAT` siempre (pasar por
  referencia); en Go lo elegís vos y se ve en el código.
- Los **slices**, **maps** y **canales** son "descriptores" chicos que apuntan a los datos:
  al copiarlos, la copia ve los mismos datos.

Los punteros de Go son seguros: no se puede hacer aritmética con ellos ni apuntar a memoria
inválida. Lo peor que puede pasar es usar un puntero `nil`, y el programa se detiene con un
mensaje claro (un `panic`).

### 3.5 Paquetes y módulos

| Concepto Go | Qué es | En Natural |
|---|---|---|
| **paquete** | una carpeta con archivos `.go` que se compilan juntos | un grupo de objetos relacionados |
| **módulo** | un proyecto: una carpeta con `go.mod` y sus paquetes | una biblioteca |
| `import "gonatural/ejercicios/07_registros_fijos"` | usar otro paquete | `CALLNAT` / `USING` |
| `go.mod` / `go.sum` | nombre del módulo, versión de Go y dependencias con versión exacta | la definición de la biblioteca y sus STEPLIBs |

No hay archivos de "proyecto" complicados: la estructura de carpetas **es** la estructura
del programa.

### 3.6 Una sola herramienta: el comando `go`

Todo se hace con un único comando, igual en todas las máquinas:

| Comando | Para qué |
|---|---|
| `go run` | compilar y ejecutar |
| `go build` | generar el ejecutable |
| `go test` | correr los tests (el framework de tests viene incluido) |
| `go vet` | buscar errores comunes |
| `gofmt` | formatear |
| `go doc` | ver documentación |
| `go get` / `go mod tidy` | manejar dependencias |

Los **tests son parte del lenguaje**: cualquier archivo `_test.go` con funciones `TestXxx`
es un test, y `go test` los encuentra y los corre. Por eso en Go se espera que todo cambio
venga con sus tests (módulo 15).

### 3.7 Genéricos (desde Go 1.18)

Desde 2022 Go permite escribir funciones que sirven para varios tipos, por ejemplo
`slices.Sort` sirve para slices de `int`, de `string` o de lo que se pueda ordenar. En este
curso los usás (las funciones de los paquetes `slices`, `maps` y `cmp` son genéricas) pero
no hace falta escribirlos. Fiel a su filosofía, Go tardó diez años en agregarlos, hasta
encontrar una forma simple.

---

## 4. Cómo "piensa" un programador Go

Algunas costumbres que vas a ver en cualquier equipo Go y en el código de este curso:

1. **Funciones chicas que hacen una sola cosa**, con nombres que dicen qué hacen. Igual que
   una buena subrutina Natural.
2. **El camino feliz va a la izquierda.** Se resuelven los errores primero y se sale
   (`return`); el código normal queda sin sangría, al final:

   ```go
   c, err := buscar(n)
   if err != nil {
       return err
   }
   // acá sigue el caso normal, sin else
   ```

3. **Recibir interfaces, devolver tipos concretos.** Una función que graba un listado recibe
   un `io.Writer` (sirve para archivo, pantalla o test) y devuelve datos concretos.
4. **Separar la lógica de la entrada/salida.** La lógica no abre archivos ni lee la terminal:
   recibe los datos o un `io.Reader`. Así se puede probar con tests (módulos 07, 14, 19).
5. **No adelantarse.** No se agregan abstracciones "por si acaso". Se escribe lo que hace
   falta hoy, claro, y se cambia cuando haga falta (los tests dan la seguridad para cambiar).
6. **Documentar lo exportado.** Cada función pública lleva un comentario que empieza con su
   nombre; `go doc` lo muestra. Es lo que estás leyendo en cada `ejercicios.go`.

---

## 5. Los proverbios de Go

Rob Pike resumió la filosofía en una lista de frases cortas. Las más útiles para este curso:

| Proverbio | Qué quiere decir |
|---|---|
| *Clear is better than clever.* | Claro es mejor que ingenioso. Escribí para el que lee. |
| *Errors are values.* | Los errores son datos: se devuelven, se comparan, se manejan. |
| *Don't just check errors, handle them gracefully.* | No alcanza con `if err != nil`: agregá contexto o decidí qué hacer. |
| *Make the zero value useful.* | Que una variable recién declarada ya sirva. |
| *The bigger the interface, the weaker the abstraction.* | Interfaces chicas: uno o dos métodos. |
| *A little copying is better than a little dependency.* | Mejor repetir unas líneas que depender de una librería para algo trivial. |
| *Don't communicate by sharing memory, share memory by communicating.* | Entre goroutines, pasate los datos por canales. |
| *Concurrency is not parallelism.* | Organizar tareas independientes no es lo mismo que ejecutarlas a la vez. |
| *gofmt's style is no one's favorite, yet gofmt is everyone's favorite.* | El formato de `gofmt` no es el preferido de nadie, pero todos prefieren que exista. |

---

## 6. Resumen: Natural y Go, cara a cara

| | Natural / ADABAS | Go |
|---|---|---|
| Dónde corre | dentro del núcleo de Natural (mainframe, Unix, Windows) | ejecutable propio, en cualquier sistema |
| Compilación | `STOW` / `CATALOG` → objeto catalogado | `go build` → ejecutable independiente |
| Tipos | formatos `(A)`, `(N)`, `(P)`, `(D)`, largo fijo | tipos estáticos, strings y slices sin largo fijo |
| Datos | vistas sobre archivos ADABAS | structs; bases SQL con `database/sql` |
| Errores | `ON ERROR`, `*ERROR-NR`, `IF NO RECORDS FOUND` | el error es un valor que se revisa en cada llamada |
| Reportes | `AT BREAK`, `AT TOP OF PAGE`, máscaras `EM=` | se programan (y se prueban con tests) |
| Online | mapas, `INPUT`, `REINPUT` | servicios HTTP que reciben y devuelven JSON |
| Batch | JCL + work files + `TERMINATE n` | ejecutable + archivos + `os.Exit(n)` |
| Concurrencia | jobs en paralelo, manejados por el scheduler | goroutines y canales dentro del programa |
| Memoria | la maneja Natural | la maneja el recolector de basura |
| Tests | corridas de prueba y comparación de listados | `go test`, incluido en el lenguaje |

---

## 7. Para seguir aprendiendo

- **Tour de Go** (interactivo, en el navegador): <https://go.dev/tour/>
- **Effective Go** (cómo escribir Go "idiomático"): <https://go.dev/doc/effective_go>
- **Documentación de la biblioteca estándar**: <https://pkg.go.dev/std>
- **Go Proverbs** (los proverbios, con la charla de Rob Pike): <https://go-proverbs.github.io/>
- **Go by Example** (ejemplos cortos por tema): <https://gobyexample.com/>
- En la terminal: `go doc fmt.Sprintf`, `go doc strings`, `go doc ./ejercicios/12_corte_control`.
