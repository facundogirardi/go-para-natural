// Package fechas — Módulo 18: Fechas con time.Time.
//
// En Natural las fechas tienen su propio formato (D), y se convierten desde y
// hacia texto con máscaras (EM=...). En los work files y en ADABAS muchas
// veces se guardan como (N8) o (A8) AAAAMMDD. En Go se usa time.Time.
//
// # Equivalencias
//
//	Natural                                         Go
//	----------------------------------------------  --------------------------------------------
//	1 #FECHA (D)                                    var fecha time.Time
//	*DATX  (fecha de hoy)  /  *TIMX                 time.Now()
//	MOVE EDITED #A8 TO #FECHA (EM=YYYYMMDD)         t, err := time.Parse("20060102", a8)
//	MOVE EDITED #FECHA (EM=DD/MM/YYYY) TO #A10      a10 := t.Format("02/01/2006")
//	#FECHA := #FECHA + 30   (suma días a una D)     t = t.AddDate(0, 0, 30)
//	#DIAS := #D2 - #D1                              int(d2.Sub(d1).Hours() / 24)
//	MOVE EDITED #FECHA (EM=N(9)) TO #NOMBRE-DIA     t.Weekday()   (time.Sunday = 0 ... time.Saturday = 6)
//	MOVE EDITED #FECHA (EM=YYYY) TO #ANIO ...       t.Year(), t.Month(), t.Day()
//	IF #D1 > #D2                                    if d1.After(d2)
//	*DATN  (fecha de hoy como N8)                   time.Now().Format("20060102")
//
// # El "layout" de Go
//
// Go NO usa "AAAA", "MM", "DD": usa una fecha de ejemplo fija,
// el lunes 2 de enero de 2006 a las 15:04:05:
//
//	"2006" = año   "01" = mes   "02" = día   "15" = hora   "04" = minuto   "05" = segundo
//
//	time.Parse("20060102", "20261206")   // AAAAMMDD
//	t.Format("02/01/2006")               // DD/MM/AAAA
//	t.Format("2006-01-02")               // ISO
//
// # Construir una fecha
//
//	time.Date(2026, time.December, 6, 0, 0, 0, 0, time.UTC)
//
// En este módulo trabajamos siempre en UTC y a las 00:00, para que no
// aparezcan problemas de horario de verano ni de zonas horarias.
//
// # Cuidado: AddDate "desborda"
//
//	31/01/2026 + 1 mes = time.Date(2026, 2, 31) = ¡03/03/2026!
//
// Go normaliza el 31 de febrero al 3 de marzo. En sistemas de cuotas eso es
// un error: el vencimiento correcto es el último día de febrero. El
// ejercicio SumarMeses lo resuelve.
//
// # Comparar fechas
//
//	a.Before(b), a.After(b), a.Equal(b)    // no uses == con time.Time
//
// # Cómo practicar
//
//	go test ./ejercicios/18_fechas/
package fechas
