package errores

import (
	"errors"
	"strings"
	"testing"
)

func bancoDePrueba(t *testing.T) *Banco {
	t.Helper()
	b := NuevoBanco()
	if b == nil || b.cuentas == nil {
		t.Fatal("NuevoBanco() debe devolver un *Banco con el map inicializado (make)")
	}
	if err := b.Abrir("CTA1", 10000); err != nil {
		t.Fatalf("Abrir(CTA1) devolvió error: %v", err)
	}
	if err := b.Abrir("CTA2", 500); err != nil {
		t.Fatalf("Abrir(CTA2) devolvió error: %v", err)
	}
	return b
}

func verSaldo(t *testing.T, b *Banco, cuenta string, want int64) {
	t.Helper()
	got, err := b.Saldo(cuenta)
	if err != nil || got != want {
		t.Errorf("Saldo(%s) = (%d, %v); se esperaba (%d, nil)", cuenta, got, err, want)
	}
}

func TestAbrirYSaldo(t *testing.T) {
	b := bancoDePrueba(t)
	verSaldo(t, b, "CTA1", 10000)
	if err := b.Abrir("CTA1", 1); !errors.Is(err, ErrCuentaExistente) {
		t.Errorf("Abrir cuenta existente: error = %v; se esperaba ErrCuentaExistente", err)
	}
	if err := b.Abrir("CTA9", -1); !errors.Is(err, ErrImporteInvalido) {
		t.Errorf("Abrir con saldo negativo: error = %v; se esperaba ErrImporteInvalido", err)
	}
	if _, err := b.Saldo("NOEXISTE"); !errors.Is(err, ErrCuentaInexistente) {
		t.Errorf("Saldo de cuenta inexistente: error = %v; se esperaba ErrCuentaInexistente", err)
	}
}

func TestDepositar(t *testing.T) {
	b := bancoDePrueba(t)
	if err := b.Depositar("CTA2", 250); err != nil {
		t.Errorf("Depositar devolvió error: %v", err)
	}
	verSaldo(t, b, "CTA2", 750)
	if err := b.Depositar("CTA2", 0); !errors.Is(err, ErrImporteInvalido) {
		t.Errorf("Depositar 0: error = %v; se esperaba ErrImporteInvalido", err)
	}
	if err := b.Depositar("XXX", 10); !errors.Is(err, ErrCuentaInexistente) {
		t.Errorf("Depositar en cuenta inexistente: error = %v; se esperaba ErrCuentaInexistente", err)
	}
}

func TestExtraer(t *testing.T) {
	b := bancoDePrueba(t)
	if err := b.Extraer("CTA1", 4000); err != nil {
		t.Errorf("Extraer devolvió error: %v", err)
	}
	verSaldo(t, b, "CTA1", 6000)
	if err := b.Extraer("CTA1", 6001); !errors.Is(err, ErrSaldoInsuficiente) {
		t.Errorf("Extraer de más: error = %v; se esperaba ErrSaldoInsuficiente", err)
	}
	verSaldo(t, b, "CTA1", 6000)
	if err := b.Extraer("CTA1", 6000); err != nil {
		t.Errorf("Extraer el saldo exacto devolvió error: %v", err)
	}
	verSaldo(t, b, "CTA1", 0)
	if err := b.Extraer("CTA1", -5); !errors.Is(err, ErrImporteInvalido) {
		t.Errorf("Extraer negativo: error = %v; se esperaba ErrImporteInvalido", err)
	}
	if err := b.Extraer("NADA", 5); !errors.Is(err, ErrCuentaInexistente) {
		t.Errorf("Extraer de inexistente: error = %v; se esperaba ErrCuentaInexistente", err)
	}
}

func TestTransferir(t *testing.T) {
	b := bancoDePrueba(t)
	if err := b.Transferir("CTA1", "CTA2", 3000); err != nil {
		t.Fatalf("Transferir devolvió error: %v", err)
	}
	verSaldo(t, b, "CTA1", 7000)
	verSaldo(t, b, "CTA2", 3500)

	fallos := []struct {
		origen, destino string
		importe         int64
		want            error
	}{
		{"CTA2", "CTA1", 999999, ErrSaldoInsuficiente},
		{"CTA1", "NOEXISTE", 100, ErrCuentaInexistente},
		{"NOEXISTE", "CTA1", 100, ErrCuentaInexistente},
		{"CTA1", "CTA2", 0, ErrImporteInvalido},
	}
	for _, f := range fallos {
		err := b.Transferir(f.origen, f.destino, f.importe)
		if !errors.Is(err, f.want) {
			t.Errorf("Transferir(%s, %s, %d): error = %v; se esperaba %v", f.origen, f.destino, f.importe, err, f.want)
			continue
		}
		prefijo := "transferencia " + f.origen + " -> " + f.destino + ": "
		if !strings.HasPrefix(err.Error(), prefijo) {
			t.Errorf("el mensaje de error %q debería empezar con %q", err.Error(), prefijo)
		}
	}
	// Atomicidad: después de los fallos los saldos no cambiaron.
	verSaldo(t, b, "CTA1", 7000)
	verSaldo(t, b, "CTA2", 3500)
}

func TestValidarFecha(t *testing.T) {
	for _, f := range []string{"20261206", "20240229", "20000229", "19991231", "00010101"} {
		if err := ValidarFecha(f); err != nil {
			t.Errorf("ValidarFecha(%q) = %v; se esperaba nil", f, err)
		}
	}

	casos := map[string]string{
		"2026126":   "formato",
		"202612061": "formato",
		"2026-12-6": "formato",
		"2026120A":  "formato",
		"00001201":  "anio",
		"20261301":  "mes",
		"20260001":  "mes",
		"20260230":  "dia",
		"20250229":  "dia",
		"19000229":  "dia",
		"20260431":  "dia",
		"20260100":  "dia",
	}
	for fecha, campo := range casos {
		err := ValidarFecha(fecha)
		var ev *ErrorValidacion
		if !errors.As(err, &ev) {
			t.Errorf("ValidarFecha(%q) = %v; se esperaba un *ErrorValidacion", fecha, err)
			continue
		}
		if ev.Campo != campo {
			t.Errorf("ValidarFecha(%q): Campo = %q; se esperaba %q", fecha, ev.Campo, campo)
		}
	}
}
