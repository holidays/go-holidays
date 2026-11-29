package engine

import (
	"fmt"
	"sort"
	"time"

	"github.com/holidays/go-holidays/internal/calc"
	"github.com/holidays/go-holidays/internal/definition"
)

// krSubstituteMethod is the name kr.yaml uses for its substitute holiday
// (대체공휴일) entries. Those entries are skipped when the method reads the
// year's holidays, so it never calls itself.
const krSubstituteMethod = "kr_substitute_holiday"

// krTrigger says which days off a holiday earns a substitute for.
type krTrigger int

const (
	// krSundayOrOverlap: a Sunday, or a day shared with another holiday.
	krSundayOrOverlap krTrigger = iota + 1
	// krWeekendOrOverlap: a Saturday, a Sunday, or a shared day.
	krWeekendOrOverlap
)

// krEligibility is one holiday's substitute rule and the first year it applies.
type krEligibility struct {
	trigger krTrigger
	from    int
}

// krFirstSubstituteYear is the first year any kr holiday earns a substitute.
const krFirstSubstituteYear = 2014

// krSubstituteEligible maps a kr.yaml holiday name to its substitute rule.
// Holidays missing from the map (신정, 현충일) never earn a substitute.
var krSubstituteEligible = map[string]krEligibility{
	"설날 연휴":  {krSundayOrOverlap, 2014},
	"설날":     {krSundayOrOverlap, 2014},
	"추석 연휴":  {krSundayOrOverlap, 2014},
	"추석":     {krSundayOrOverlap, 2014},
	"어린이날":   {krWeekendOrOverlap, 2014},
	"광복절":    {krWeekendOrOverlap, 2021},
	"개천절":    {krWeekendOrOverlap, 2021},
	"한글날":    {krWeekendOrOverlap, 2021},
	"3·1절":   {krWeekendOrOverlap, 2022},
	"석가탄신일":  {krWeekendOrOverlap, 2023},
	"부처님오신날": {krWeekendOrOverlap, 2023},
	"크리스마스":  {krWeekendOrOverlap, 2023},
	"노동절":    {krWeekendOrOverlap, 2026},
	"제헌절":    {krWeekendOrOverlap, 2026},
}

// krHoliday is one resolved kr holiday.
type krHoliday struct {
	name string
	date time.Time
}

func init() {
	// Seollal eve (설날 연휴): the day before Seollal, which is the first day of
	// the first lunar month.
	RegisterMethod("kr_seollal_eve", func(a MethodArgs) (time.Time, error) {
		seollal, err := calc.LunarToSolar(a.Year, 1, 1, a.Region)
		if err != nil {
			return time.Time{}, err
		}
		return seollal.AddDate(0, 0, -1), nil
	})

	// Substitute holiday (대체공휴일): the Day-th substitute of the year in
	// date order, or zero when the year has fewer than Day of them.
	RegisterMethod(krSubstituteMethod, func(a MethodArgs) (time.Time, error) {
		if a.Year < krFirstSubstituteYear || a.Day < 1 {
			return time.Time{}, nil
		}
		subs, err := krSubstituteHolidays(a.Year)
		if err != nil {
			return time.Time{}, err
		}
		if a.Day > len(subs) {
			return time.Time{}, nil
		}
		return subs[a.Day-1], nil
	})
}

// krSubstituteHolidays returns every substitute holiday of year in date order.
// Each trigger date, walked in order, gets the first following day that is
// not a weekend, not a kr holiday and not already taken by an earlier trigger.
func krSubstituteHolidays(year int) ([]time.Time, error) {
	holidays, err := krFormalHolidays(year)
	if err != nil {
		return nil, err
	}
	var (
		perDay = map[time.Time]int{}
		taken  = map[time.Time]bool{}
		subs   []time.Time
	)
	for _, h := range holidays {
		perDay[h.date]++
	}
	for _, d := range krTriggerDates(year, holidays, perDay) {
		s := d.AddDate(0, 0, 1)
		for isWeekend(s) || perDay[s] > 0 || taken[s] {
			s = s.AddDate(0, 0, 1)
		}
		taken[s] = true
		subs = append(subs, s)
	}
	sort.Slice(subs, func(i, j int) bool { return subs[i].Before(subs[j]) })
	return subs, nil
}

// krFormalHolidays resolves the formal kr holidays of year, leaving out the
// substitute entries themselves and any rule that yields no date that year.
func krFormalHolidays(year int) ([]krHoliday, error) {
	var out []krHoliday
	for _, r := range rulesForCountry("kr") {
		if r.Function == krSubstituteMethod || r.Type == definition.Informal || !r.AppliesIn(year) {
			continue
		}
		d, err := computeDate(r, year)
		if err != nil {
			return nil, fmt.Errorf("kr %s: %w", r.Name, err)
		}
		if d.IsZero() {
			continue
		}
		out = append(out, krHoliday{name: r.Name, date: d})
	}
	return out, nil
}

// krTriggerDates returns, sorted and without repeats, the dates on which an
// eligible holiday falls on a day off its rule covers (Sunday, Saturday for
// krWeekendOrOverlap, or a day with two or more holidays).
func krTriggerDates(year int, holidays []krHoliday, perDay map[time.Time]int) []time.Time {
	var (
		seen = map[time.Time]bool{}
		out  []time.Time
	)
	for _, h := range holidays {
		rule, ok := krSubstituteEligible[h.name]
		if !ok || year < rule.from || seen[h.date] {
			continue
		}
		wd := h.date.Weekday()
		sat := wd == time.Saturday && rule.trigger == krWeekendOrOverlap
		if wd != time.Sunday && !sat && perDay[h.date] < 2 {
			continue
		}
		seen[h.date] = true
		out = append(out, h.date)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Before(out[j]) })
	return out
}

// isWeekend reports whether d is a Saturday or a Sunday.
func isWeekend(d time.Time) bool {
	return d.Weekday() == time.Saturday || d.Weekday() == time.Sunday
}
