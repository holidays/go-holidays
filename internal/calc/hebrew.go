package calc

import "time"

const (
	// hebrewEpochJDN is the Julian day number of 1 Tishrei of Hebrew year 1
	// (Monday, 7 October 3761 BCE proleptic Julian).
	hebrewEpochJDN = 347998

	// hebrewNewYearMonth is Tishrei, the month in which the year number
	// changes. Months are numbered from Nisan = 1.
	hebrewNewYearMonth = 7
)

// HebrewToGregorian converts a date in the Hebrew calendar to its Gregorian
// equivalent.
//
// The calendar is arithmetic, as fixed since the 4th century. Unlike the
// Islamic calendar it does not depend on sightings or proclamations, so the
// result is exact. The algorithm is from Reingold and Dershowitz,
// "Calendrical Calculations".
//
// Months are numbered from Nisan = 1, while the year number changes at
// Tishrei = 7. Adar is 12, and Adar II, which only leap years have, is 13.
func HebrewToGregorian(hebrewYear, hebrewMonth, hebrewDay int) time.Time {
	jdn := hebrewNewYearJDN(hebrewYear) + hebrewDay - 1
	for _, month := range hebrewMonthsBefore(hebrewYear, hebrewMonth) {
		jdn += daysInHebrewMonth(hebrewYear, month)
	}
	return unixEpoch.AddDate(0, 0, jdn-unixEpochJDN)
}

// hebrewNewYearJDN returns the Julian day number of Rosh Hashanah. On top of
// the weekday rule in hebrewElapsedDays it is postponed when a year would
// otherwise have an impossible length.
func hebrewNewYearJDN(year int) int {
	current := hebrewElapsedDays(year)
	jdn := hebrewEpochJDN + current
	if hebrewElapsedDays(year+1)-current == 356 {
		return jdn + 2
	}
	if current-hebrewElapsedDays(year-1) == 382 {
		return jdn + 1
	}
	return jdn
}

// hebrewElapsedDays returns the days from the epoch to the mean new moon of
// the year's Tishrei, moved a day later when that would put Rosh Hashanah on
// a Sunday, Wednesday or Friday. An hour has 1080 parts, so a day has 25920
// and a mean lunar month 29 days and 13753 parts.
func hebrewElapsedDays(year int) int {
	months := (235*year - 234) / 19
	days := 29*months + (12084+13753*months)/25920
	if 3*(days+1)%7 < 3 {
		return days + 1
	}
	return days
}

// hebrewMonthsBefore returns the months of the year that precede the given
// one, in calendar order from Tishrei.
func hebrewMonthsBefore(year, month int) []int {
	var months []int
	if month >= hebrewNewYearMonth {
		for m := hebrewNewYearMonth; m < month; m++ {
			months = append(months, m)
		}
		return months
	}
	lastMonth := 12
	if isHebrewLeapYear(year) {
		lastMonth = 13
	}
	for m := hebrewNewYearMonth; m <= lastMonth; m++ {
		months = append(months, m)
	}
	for m := 1; m < month; m++ {
		months = append(months, m)
	}
	return months
}

func isHebrewLeapYear(year int) bool {
	return (7*year+1)%19 < 7
}

func daysInHebrewMonth(year, month int) int {
	switch month {
	case 2, 4, 6, 10, 13:
		return 29
	case 8:
		if daysInHebrewYear(year)%10 != 5 {
			return 29
		}
	case 9:
		if daysInHebrewYear(year)%10 == 3 {
			return 29
		}
	case 12:
		if !isHebrewLeapYear(year) {
			return 29
		}
	}
	return 30
}

func daysInHebrewYear(year int) int {
	return hebrewNewYearJDN(year+1) - hebrewNewYearJDN(year)
}
