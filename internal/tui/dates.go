package tui

import (
	"fmt"
	"time"
)

// ptMonthsShort holds the pt-BR three-letter month abbreviations, since Go's
// time package only formats month names in English.
var ptMonthsShort = [...]string{
	"jan", "fev", "mar", "abr", "mai", "jun",
	"jul", "ago", "set", "out", "nov", "dez",
}

// fmtDate renders a date as "02 mar 2006" using pt-BR month names.
func fmtDate(t time.Time) string {
	return fmt.Sprintf("%02d %s %d", t.Day(), ptMonthsShort[t.Month()-1], t.Year())
}

// fmtMonthYear renders a date as "mar/06" using pt-BR month names.
func fmtMonthYear(t time.Time) string {
	return fmt.Sprintf("%s/%02d", ptMonthsShort[t.Month()-1], t.Year()%100)
}
