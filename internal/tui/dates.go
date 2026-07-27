package tui

import (
	"fmt"
	"time"

	"github.com/carloslimasis/skald/internal/i18n"
)

// fmtDate renders a date as "02 mar 2006" using localized month abbreviations,
// since Go's time package only formats month names in English.
func fmtDate(t time.Time) string {
	return fmt.Sprintf("%02d %s %d", t.Day(), i18n.MonthName(nil, t.Month()), t.Year())
}

// fmtMonthYear renders a date as "mar/06" using localized month abbreviations.
func fmtMonthYear(t time.Time) string {
	return fmt.Sprintf("%s/%02d", i18n.MonthName(nil, t.Month()), t.Year()%100)
}
