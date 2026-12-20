package engine

import (
	"time"

	"github.com/holidays/go-holidays/internal/calc"
)

// Hebrew month numbers, counted from Nisan.
const (
	hebrewNisan   = 1
	hebrewIyar    = 2
	hebrewTishrei = 7
	hebrewKislev  = 9
)

// Jewish holidays, calculated from the Hebrew calendar (calc package) and
// shared by every region that has them.
//
// A Jewish holiday starts at sunset. The date returned is the day that
// follows, so Hanukkah 2026, whose first candle is lit on the evening of
// December 4, is 2026-12-05.
func init() {
	// First day of Passover, 15 Nisan.
	RegisterMethod("passover", func(a MethodArgs) (time.Time, error) {
		return hebrewSpringDate(a.Year, hebrewNisan, 15), nil
	})
	RegisterMethod("yom_haatzmaut", func(a MethodArgs) (time.Time, error) {
		return yomHaatzmaut(a.Year), nil
	})
	// First day of Rosh Hashanah, 1 Tishrei.
	RegisterMethod("rosh_hashanah", func(a MethodArgs) (time.Time, error) {
		return hebrewAutumnDate(a.Year, hebrewTishrei, 1), nil
	})
	// 10 Tishrei.
	RegisterMethod("yom_kippur", func(a MethodArgs) (time.Time, error) {
		return hebrewAutumnDate(a.Year, hebrewTishrei, 10), nil
	})
	// First day of Hanukkah, 25 Kislev.
	RegisterMethod("hanukkah", func(a MethodArgs) (time.Time, error) {
		return hebrewAutumnDate(a.Year, hebrewKislev, 25), nil
	})
}

// hebrewSpringDate returns the Gregorian date of a Hebrew date between
// January and Rosh Hashanah of year. The Hebrew year changes in autumn, so a
// Gregorian year covers parts of two of them.
func hebrewSpringDate(year, hebrewMonth, hebrewDay int) time.Time {
	return calc.HebrewToGregorian(year+3760, hebrewMonth, hebrewDay)
}

// yomHaatzmaut returns Israel's Independence Day, 5 Iyar. It is moved so that
// neither it nor Memorial Day, the day before, touches Shabbat: a Friday or
// Saturday goes back to Thursday and, since 2004, a Monday goes on to Tuesday.
func yomHaatzmaut(year int) time.Time {
	date := hebrewSpringDate(year, hebrewIyar, 5)
	switch date.Weekday() {
	case time.Friday:
		return date.AddDate(0, 0, -1)
	case time.Saturday:
		return date.AddDate(0, 0, -2)
	case time.Monday:
		if year >= 2004 {
			return date.AddDate(0, 0, 1)
		}
	}
	return date
}

// hebrewAutumnDate returns the Gregorian date of a Hebrew date between Rosh
// Hashanah and the end of year.
func hebrewAutumnDate(year, hebrewMonth, hebrewDay int) time.Time {
	return calc.HebrewToGregorian(year+3761, hebrewMonth, hebrewDay)
}
