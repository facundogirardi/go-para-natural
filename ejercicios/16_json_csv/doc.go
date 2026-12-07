// Package formatos — Módulo 16: JSON y CSV, los formatos de intercambio actuales.
//
// Los registros de ancho fijo siguen vivos en el mainframe, pero cuando los
// sistemas "nuevos" piden datos, los piden en JSON (APIs) o CSV (planillas).
// Este módulo es el puente: leer y escribir ambos formatos, y convertir un
// archivo de ancho fijo a JSON.
//
// # JSON
//
// Un struct se convierte a JSON con encoding/json. Las "etiquetas" (tags)
// entre comillas invertidas indican el nombre del campo en el JSON:
//
//	type Cliente struct {
//	    ID     int    `json:"id"`
//	    Email  string `json:"email,omitempty"` // omitempty: no se escribe si está vacío
//	}
//
//	datos, err := json.Marshal(c)          // struct -> []byte JSON
//	err := json.Unmarshal(datos, &c)       // JSON -> struct (¡pasá un puntero!)
//	json.NewDecoder(r).Decode(&lista)      // leer JSON desde un io.Reader
//	enc := json.NewEncoder(w)              // escribir JSON a un io.Writer
//	enc.SetIndent("", "  ")                // con sangría de 2 espacios
//
// Sólo se exportan a JSON los campos con MAYÚSCULA inicial.
//
// Es como una LDA "autodescriptiva": cada dato viaja con su nombre, no
// importa la posición ni el largo.
//
// # CSV
//
//	r := csv.NewReader(entrada)
//	r.Comma = ';'                          // separador (por defecto ',')
//	registros, err := r.ReadAll()          // [][]string: filas y columnas
//
//	w := csv.NewWriter(salida)
//	w.Comma = ';'
//	w.Write([]string{"1", "ACME"})
//	w.Flush()                              // ¡como siempre, Flush!
//	err := w.Error()
//
// El paquete csv maneja solo las comillas: un nombre con ';' adentro se
// escribe entre comillas y se lee bien.
//
// # Cómo practicar
//
//	go test ./ejercicios/16_json_csv/
package formatos
