//go:build solucion

package errores

import (
	"fmt"
	"strconv"
)

func NuevoBanco() *Banco {
	return &Banco{cuentas: make(map[string]int64)}
}

func (b *Banco) Abrir(cuenta string, saldoInicial int64) error {
	if saldoInicial < 0 {
		return ErrImporteInvalido
	}
	if _, existe := b.cuentas[cuenta]; existe {
		return ErrCuentaExistente
	}
	b.cuentas[cuenta] = saldoInicial
	return nil
}

func (b *Banco) Saldo(cuenta string) (int64, error) {
	saldo, existe := b.cuentas[cuenta]
	if !existe {
		return 0, ErrCuentaInexistente
	}
	return saldo, nil
}

func (b *Banco) Depositar(cuenta string, importe int64) error {
	if importe <= 0 {
		return ErrImporteInvalido
	}
	if _, existe := b.cuentas[cuenta]; !existe {
		return ErrCuentaInexistente
	}
	b.cuentas[cuenta] += importe
	return nil
}

func (b *Banco) Extraer(cuenta string, importe int64) error {
	if importe <= 0 {
		return ErrImporteInvalido
	}
	saldo, existe := b.cuentas[cuenta]
	if !existe {
		return ErrCuentaInexistente
	}
	if saldo < importe {
		return ErrSaldoInsuficiente
	}
	b.cuentas[cuenta] = saldo - importe
	return nil
}

func (b *Banco) Transferir(origen, destino string, importe int64) error {
	envolver := func(err error) error {
		return fmt.Errorf("transferencia %s -> %s: %w", origen, destino, err)
	}
	if importe <= 0 {
		return envolver(ErrImporteInvalido)
	}
	saldoOrigen, existe := b.cuentas[origen]
	if !existe {
		return envolver(ErrCuentaInexistente)
	}
	if _, existe := b.cuentas[destino]; !existe {
		return envolver(ErrCuentaInexistente)
	}
	if saldoOrigen < importe {
		return envolver(ErrSaldoInsuficiente)
	}
	b.cuentas[origen] -= importe
	b.cuentas[destino] += importe
	return nil
}

func esBisiesto(anio int) bool {
	return anio%4 == 0 && (anio%100 != 0 || anio%400 == 0)
}

func ValidarFecha(fecha string) error {
	if len(fecha) != 8 {
		return &ErrorValidacion{Campo: "formato", Motivo: "debe tener 8 dígitos AAAAMMDD"}
	}
	for _, c := range fecha {
		if c < '0' || c > '9' {
			return &ErrorValidacion{Campo: "formato", Motivo: "contiene caracteres no numéricos"}
		}
	}
	anio, _ := strconv.Atoi(fecha[0:4])
	mes, _ := strconv.Atoi(fecha[4:6])
	dia, _ := strconv.Atoi(fecha[6:8])
	if anio == 0 {
		return &ErrorValidacion{Campo: "anio", Motivo: "el año no puede ser 0000"}
	}
	if mes < 1 || mes > 12 {
		return &ErrorValidacion{Campo: "mes", Motivo: fmt.Sprintf("mes %d fuera de rango", mes)}
	}
	diasDelMes := [13]int{0, 31, 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31}
	maxDia := diasDelMes[mes]
	if mes == 2 && esBisiesto(anio) {
		maxDia = 29
	}
	if dia < 1 || dia > maxDia {
		return &ErrorValidacion{Campo: "dia", Motivo: fmt.Sprintf("día %d fuera de rango (máximo %d)", dia, maxDia)}
	}
	return nil
}
