//go:build !solucion

package formatos

import "io"

// Ejercicio 16.1 — ClienteAJSON
//
// Devolvé el JSON compacto del cliente (json.Marshal).
//
//	{"id":1,"nombre":"ACME","saldo_centavos":12345,"activo":true}
//
// (el email no aparece si está vacío, por el omitempty)
func ClienteAJSON(c Cliente) (string, error) {
	// TODO: implementar
	return "", nil
}

// Ejercicio 16.2 — JSONACliente
//
// Convertí el JSON en Cliente (json.Unmarshal).
//   - JSON mal formado: devolvé el error de Unmarshal (envuelto o no).
//   - Si el ID resultante es <= 0 o el nombre está vacío: ErrDatoInvalido.
//
// Con error devolvé Cliente{}.
func JSONACliente(s string) (Cliente, error) {
	// TODO: implementar
	return Cliente{}, nil
}

// Ejercicio 16.3 — LeerClientesJSON
//
// r contiene un ARRAY JSON de clientes: [ {...}, {...} ].
// Pista: var lista []Cliente; json.NewDecoder(r).Decode(&lista)
func LeerClientesJSON(r io.Reader) ([]Cliente, error) {
	// TODO: implementar
	return nil, nil
}

// Ejercicio 16.4 — EscribirClientesJSON
//
// Escribí el array de clientes con sangría de 2 espacios:
//
//	enc := json.NewEncoder(w)
//	enc.SetIndent("", "  ")
//	enc.Encode(clientes)
//
// Si clientes es nil o vacío, debe escribirse "[]\n" (no "null").
func EscribirClientesJSON(w io.Writer, clientes []Cliente) error {
	// TODO: implementar
	return nil
}

// Ejercicio 16.5 — LeerCSV
//
// Formato (separador ';', primera línea = encabezado que se ignora):
//
//	id;nombre;email;saldo;activo
//	1;ACME SA;ventas@acme.com;1234.56;S
//	2;KIOSCO;;-10.00;N
//
// Reglas:
//   - id: entero > 0
//   - saldo: con punto y EXACTAMENTE 2 decimales, puede ser negativo
//   - activo: "S" o "N"
//
// Cualquier error de formato: fmt.Errorf("linea %d: %w", nroLinea, ErrDatoInvalido)
// (nroLinea cuenta el encabezado como línea 1). Una fila con otra cantidad de
// columnas también es error (el paquete csv lo informa; envolvelo igual con
// ErrDatoInvalido).
func LeerCSV(r io.Reader) ([]Cliente, error) {
	// TODO: implementar
	return nil, nil
}

// Ejercicio 16.6 — EscribirCSV
//
// Inverso del anterior: encabezado "id;nombre;email;saldo;activo" y una línea
// por cliente. El saldo con 2 decimales ("1234.56", "-0.05", "0.00").
// Usá csv.Writer con Comma = ';' (así los nombres con ';' quedan entre comillas).
func EscribirCSV(w io.Writer, clientes []Cliente) error {
	// TODO: implementar
	return nil
}

// Ejercicio 16.7 — ConvertirFijoAJSON (migración)
//
// Leé un work file de ancho fijo con el layout del módulo 07 (39 caracteres):
//
//	#ID (N6) | #NOMBRE (A20) | #SIGNO (A1) + #SALDO (N9.2) | #ESTADO (A1) 'A'/'B'
//
// y escribí en w el array JSON (mismo formato que EscribirClientesJSON).
// Las líneas vacías se ignoran. Ante el primer registro inválido, devolvé
// (0, fmt.Errorf("linea %d: %w", nro, ErrDatoInvalido)) sin escribir nada.
// Si todo va bien, devolvé la cantidad de clientes convertidos.
func ConvertirFijoAJSON(r io.Reader, w io.Writer) (int, error) {
	// TODO: implementar
	return 0, nil
}
