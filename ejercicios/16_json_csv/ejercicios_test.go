package formatos

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

func TestClienteAJSON(t *testing.T) {
	casos := []struct {
		c    Cliente
		want string
	}{
		{Cliente{1, "ACME", "", 12345, true}, `{"id":1,"nombre":"ACME","saldo_centavos":12345,"activo":true}`},
		{Cliente{2, "Ñandú \"SA\"", "a@b.com", -5, false}, `{"id":2,"nombre":"Ñandú \"SA\"","email":"a@b.com","saldo_centavos":-5,"activo":false}`},
	}
	for _, c := range casos {
		got, err := ClienteAJSON(c.c)
		if err != nil || got != c.want {
			t.Errorf("ClienteAJSON(%+v) =\n  (%s, %v)\nse esperaba\n  %s", c.c, got, err, c.want)
		}
	}
}

func TestJSONACliente(t *testing.T) {
	got, err := JSONACliente(`{"id": 7, "nombre": "KIOSCO", "email": "k@k.com", "saldo_centavos": 100, "activo": true, "extra": 1}`)
	want := Cliente{7, "KIOSCO", "k@k.com", 100, true}
	if err != nil || got != want {
		t.Errorf("JSONACliente = (%+v, %v); se esperaba (%+v, nil)", got, err, want)
	}
	for _, s := range []string{`{"id": 0, "nombre": "X"}`, `{"id": 5, "nombre": "  "}`, `{"nombre": "SIN ID"}`} {
		if got, err := JSONACliente(s); !errors.Is(err, ErrDatoInvalido) || got != (Cliente{}) {
			t.Errorf("JSONACliente(%s) = (%+v, %v); se esperaba ErrDatoInvalido", s, got, err)
		}
	}
	for _, s := range []string{`{"id": 5, "nombre": "X"`, `no es json`, `{"id": "cinco", "nombre": "X"}`} {
		if got, err := JSONACliente(s); err == nil || got != (Cliente{}) {
			t.Errorf("JSONACliente(%s) = (%+v, %v); se esperaba un error", s, got, err)
		}
	}
}

func TestLeerClientesJSON(t *testing.T) {
	entrada := `[
	  {"id": 1, "nombre": "A", "saldo_centavos": 10, "activo": true},
	  {"id": 2, "nombre": "B", "email": "b@b", "saldo_centavos": -3, "activo": false}
	]`
	got, err := LeerClientesJSON(strings.NewReader(entrada))
	want := []Cliente{{1, "A", "", 10, true}, {2, "B", "b@b", -3, false}}
	if err != nil || !slices.Equal(got, want) {
		t.Errorf("LeerClientesJSON = (%+v, %v); se esperaba (%+v, nil)", got, err, want)
	}
	if _, err := LeerClientesJSON(strings.NewReader(`[{"id": 1,]`)); err == nil {
		t.Errorf("LeerClientesJSON con JSON roto debería devolver error")
	}
}

func TestEscribirClientesJSON(t *testing.T) {
	var sb strings.Builder
	err := EscribirClientesJSON(&sb, []Cliente{{1, "A", "", 10, true}, {2, "B", "b@b", -3, false}})
	want := `[
  {
    "id": 1,
    "nombre": "A",
    "saldo_centavos": 10,
    "activo": true
  },
  {
    "id": 2,
    "nombre": "B",
    "email": "b@b",
    "saldo_centavos": -3,
    "activo": false
  }
]
`
	if err != nil || sb.String() != want {
		t.Errorf("EscribirClientesJSON =\n%s\nse esperaba\n%s", sb.String(), want)
	}
	sb.Reset()
	EscribirClientesJSON(&sb, nil)
	if sb.String() != "[]\n" {
		t.Errorf("EscribirClientesJSON(nil) = %q; se esperaba \"[]\\n\"", sb.String())
	}
}

func TestLeerCSV(t *testing.T) {
	entrada := "id;nombre;email;saldo;activo\n" +
		"1;ACME SA;ventas@acme.com;1234.56;S\n" +
		"2;KIOSCO;;-10.00;N\n" +
		"3;\"LOPEZ; HNOS\";;0.05;S\n"
	got, err := LeerCSV(strings.NewReader(entrada))
	want := []Cliente{
		{1, "ACME SA", "ventas@acme.com", 123456, true},
		{2, "KIOSCO", "", -1000, false},
		{3, "LOPEZ; HNOS", "", 5, true},
	}
	if err != nil || !slices.Equal(got, want) {
		t.Errorf("LeerCSV =\n  (%+v, %v)\nse esperaba\n  %+v", got, err, want)
	}

	malas := map[string]string{
		"id no numérico":       "X;A;;1.00;S",
		"id cero":              "0;A;;1.00;S",
		"saldo sin decimales":  "1;A;;100;S",
		"saldo con 1 decimal":  "1;A;;1.5;S",
		"saldo con letras":     "1;A;;1A.00;S",
		"activo inválido":      "1;A;;1.00;X",
		"columnas de menos":    "1;A;1.00;S",
		"columnas de más":      "1;A;;1.00;S;EXTRA",
		"activo en minúsculas": "1;A;;1.00;s",
	}
	for nombre, fila := range malas {
		entrada := "id;nombre;email;saldo;activo\n1;OK;;1.00;S\n" + fila + "\n"
		_, err := LeerCSV(strings.NewReader(entrada))
		if !errors.Is(err, ErrDatoInvalido) {
			t.Errorf("%s: LeerCSV error = %v; se esperaba ErrDatoInvalido", nombre, err)
		} else if !strings.Contains(err.Error(), "linea 3") {
			t.Errorf("%s: el error %q debería indicar \"linea 3\"", nombre, err)
		}
	}
}

func TestEscribirCSV(t *testing.T) {
	var sb strings.Builder
	err := EscribirCSV(&sb, []Cliente{
		{1, "ACME SA", "ventas@acme.com", 123456, true},
		{3, "LOPEZ; HNOS", "", -5, false},
		{4, "CERO", "", 0, true},
	})
	want := "id;nombre;email;saldo;activo\n" +
		"1;ACME SA;ventas@acme.com;1234.56;S\n" +
		"3;\"LOPEZ; HNOS\";;-0.05;N\n" +
		"4;CERO;;0.00;S\n"
	if err != nil || sb.String() != want {
		t.Errorf("EscribirCSV =\n%s\nse esperaba\n%s", sb.String(), want)
	}
	// Ida y vuelta.
	back, err := LeerCSV(strings.NewReader(sb.String()))
	if err != nil || len(back) != 3 || back[1].Nombre != "LOPEZ; HNOS" || back[1].Saldo != -5 {
		t.Errorf("LeerCSV(EscribirCSV(x)) = (%+v, %v); no da lo mismo", back, err)
	}
}

func TestConvertirFijoAJSON(t *testing.T) {
	entrada := "000042JUAN PEREZ          +00000123450A\n\n000043MARIA GOMEZ         -00000005000B\n"
	var sb strings.Builder
	n, err := ConvertirFijoAJSON(strings.NewReader(entrada), &sb)
	if err != nil || n != 2 {
		t.Fatalf("ConvertirFijoAJSON = (%d, %v); se esperaba (2, nil)", n, err)
	}
	got, err := LeerClientesJSON(strings.NewReader(sb.String()))
	want := []Cliente{{42, "JUAN PEREZ", "", 123450, true}, {43, "MARIA GOMEZ", "", -5000, false}}
	if err != nil || !slices.Equal(got, want) {
		t.Errorf("el JSON generado contiene %+v; se esperaba %+v", got, want)
	}
	if !strings.HasPrefix(sb.String(), "[\n  {\n    \"id\": 42,") {
		t.Errorf("el JSON debe ir con sangría de 2 espacios:\n%s", sb.String())
	}

	sb.Reset()
	malo := "000042JUAN PEREZ          +00000123450A\nBASURA\n"
	n, err = ConvertirFijoAJSON(strings.NewReader(malo), &sb)
	if !errors.Is(err, ErrDatoInvalido) || n != 0 || !strings.Contains(err.Error(), "linea 2") {
		t.Errorf("con registro inválido = (%d, %v); se esperaba (0, error \"linea 2\" con ErrDatoInvalido)", n, err)
	}
	if sb.Len() != 0 {
		t.Errorf("con registro inválido no se debe escribir nada; se escribió %q", sb.String())
	}
}
