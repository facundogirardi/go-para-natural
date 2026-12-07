// Package programa — Módulo 19: Un programa ejecutable de verdad (el Natural batch del JCL).
//
// # Proyecto, módulo y paquetes
//
//	Natural                                 Go
//	--------------------------------------  ---------------------------------------------
//	Biblioteca (LOGON MILIB)                un MÓDULO: carpeta con go.mod  (go mod init nombre)
//	Objeto: programa, subprograma, LDA...   un PAQUETE: una carpeta con archivos .go
//	Programa (tipo P)                       package main + func main()
//	Subprograma (tipo N) + CALLNAT          cualquier otro paquete (import "modulo/carpeta")
//	STEPLIB (bibliotecas de soporte)        import de otros paquetes del módulo
//	STOW / CATALOG                          go build -o convertir.exe ./ruta/al/main
//	Objeto catalogado (en la FUSER)         el .exe resultante (no necesita nada más para correr)
//	Librerías de terceros                   go get github.com/... (quedan anotadas en go.mod)
//
// # El job batch
//
//	Natural batch (JCL)                     Go
//	--------------------------------------  ---------------------------------------------
//	//CMSYNIN DD *  LOGON MILIB / CONVERTIR comando: convertir.exe -entrada x.dat -salida y.csv
//	Parámetros en CMSYNIN, leídos con INPUT  argumentos, leídos con el paquete flag
//	//CMWKF01 DD DSN=...  (work file 1)     ruta recibida por parámetro → os.Open
//	//CMPRINT DD SYSOUT=*  (WRITE)          os.Stdout / fmt.Fprintln(stdout, ...)
//	Mensajes de error                       os.Stderr
//	TERMINATE 8  (condition code)           return RCParametros → os.Exit(8)
//	COND= en el step siguiente              el script que lo llama revisa $LASTEXITCODE
//
// Crear tu propio proyecto desde cero:
//
//	mkdir miproyecto && cd miproyecto
//	go mod init miproyecto
//	(crear main.go con package main y func main)
//	go run .
//	go build -o miprograma.exe .
//
// # Estructura usual
//
//	miproyecto/
//	  go.mod
//	  cmd/convertir/main.go     <- cada programa ejecutable en cmd/<nombre>/
//	  internal/...              <- paquetes que sólo usa este proyecto
//
// main.go debe ser MÍNIMO: toda la lógica va en una función que recibe los
// argumentos y los "archivos" de salida, y devuelve el código de retorno.
// Así se puede probar con tests sin ejecutar el .exe. Es lo que hace este módulo:
//
//	func main() {
//	    os.Exit(programa.Ejecutar(os.Args[1:], os.Stdout, os.Stderr))
//	}
//
// # Parámetros con el paquete flag
//
//	fs := flag.NewFlagSet("convertir", flag.ContinueOnError)
//	fs.SetOutput(io.Discard)                       // que no imprima solo
//	entrada := fs.String("entrada", "", "archivo de entrada")
//	activos := fs.Bool("solo-activos", false, "...")
//	if err := fs.Parse(args); err != nil { ... }
//	// ahora *entrada y *activos tienen los valores
//
// # El programa de este módulo: convertir
//
// Convierte un archivo de clientes de ancho fijo (layout del módulo 07) a CSV
// o JSON.
//
//	convertir -entrada clientes.dat -salida clientes.csv [-formato csv|json] [-solo-activos]
//
// Códigos de retorno (como en el mainframe):
//
//	0  = OK
//	4  = OK con advertencias (hubo registros rechazados)
//	8  = error en los parámetros
//	12 = error de archivo (no existe la entrada, no se puede crear la salida)
//
// Cuando termines los ejercicios, compilalo y probalo:
//
//	go build -o convertir.exe ./ejercicios/19_programa_cli/cmd/convertir
//	.\convertir.exe -entrada ejemplos\02_batch_listado\clientes.dat -salida clientes.json -formato json
//	echo $LASTEXITCODE        (PowerShell: muestra el código de retorno)
//
// # Cómo practicar
//
//	go test ./ejercicios/19_programa_cli/
package programa
