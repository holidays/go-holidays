package engine

import (
	"fmt"
	"time"

	"github.com/holidays/go-holidays/internal/definition"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("kr_seollal_eve", func() {
	It("returns the day before Seollal (lunar new year) for a supported region/year", func() {
		fn, ok := LookupMethod("kr_seollal_eve")
		Expect(ok).To(BeTrue())
		seollalFn, ok := LookupMethod("lunar_to_solar")
		Expect(ok).To(BeTrue())

		seollal, err := seollalFn(MethodArgs{Year: 2021, Month: 1, Day: 1, Region: "kr"})
		Expect(err).NotTo(HaveOccurred())

		got, err := fn(MethodArgs{Year: 2021, Region: "kr"})
		Expect(err).NotTo(HaveOccurred())
		Expect(got).To(Equal(seollal.AddDate(0, 0, -1)))
	})

	It("propagates an error for an unsupported region", func() {
		fn, ok := LookupMethod("kr_seollal_eve")
		Expect(ok).To(BeTrue())
		_, err := fn(MethodArgs{Year: 2021, Region: "zz_not_lunar"})
		Expect(err).To(HaveOccurred())
	})
})

// krFixtureRules mirrors kr.yaml on the definitions master branch plus
// definitions PR #414 (석가탄신일 renamed 부처님오신날 from 2018, 제헌절 formal
// until 2007), including the ten month-0 substitute entries, so the method
// sees its own rules and must skip them.
func krFixtureRules() []definition.HolidayRule {
	var (
		lunar     = "lunar_to_solar"
		until2007 = []definition.YearRange{{Kind: definition.YearRangeUntil, Years: []int{2007}}}
		until2017 = []definition.YearRange{{Kind: definition.YearRangeUntil, Years: []int{2017}}}
		from2018  = []definition.YearRange{{Kind: definition.YearRangeFrom, Years: []int{2018}}}
		informal  = []definition.YearRange{{Kind: definition.YearRangeBetween, Years: []int{2008, 2025}}}
		from      = []definition.YearRange{{Kind: definition.YearRangeFrom, Years: []int{2026}}}
		kr        = []string{"kr"}
		rules     = []definition.HolidayRule{
			{Name: "설날 연휴", Regions: kr, Month: 1, Function: "kr_seollal_eve"},
			{Name: "설날", Regions: kr, Month: 1, Mday: 1, Function: lunar},
			{Name: "설날 연휴", Regions: kr, Month: 1, Mday: 2, Function: lunar},
			{Name: "신정", Regions: kr, Month: 1, Mday: 1},
			{Name: "3·1절", Regions: kr, Month: 3, Mday: 1},
			{Name: "석가탄신일", Regions: kr, Month: 4, Mday: 8, Function: lunar, YearRanges: until2017},
			{Name: "부처님오신날", Regions: kr, Month: 4, Mday: 8, Function: lunar, YearRanges: from2018},
			{Name: "노동절", Regions: kr, Month: 5, Mday: 1, YearRanges: from},
			{Name: "어린이날", Regions: kr, Month: 5, Mday: 5},
			{Name: "현충일", Regions: kr, Month: 6, Mday: 6},
			{Name: "제헌절", Regions: kr, Month: 7, Mday: 17, YearRanges: until2007},
			{Name: "제헌절", Regions: kr, Month: 7, Mday: 17, Type: definition.Informal, YearRanges: informal},
			{Name: "제헌절", Regions: kr, Month: 7, Mday: 17, YearRanges: from},
			{Name: "추석 연휴", Regions: kr, Month: 8, Mday: 14, Function: lunar},
			{Name: "추석", Regions: kr, Month: 8, Mday: 15, Function: lunar},
			{Name: "추석 연휴", Regions: kr, Month: 8, Mday: 16, Function: lunar},
			{Name: "광복절", Regions: kr, Month: 8, Mday: 15},
			{Name: "개천절", Regions: kr, Month: 10, Mday: 3},
			{Name: "한글날", Regions: kr, Month: 10, Mday: 9},
			{Name: "크리스마스", Regions: kr, Month: 12, Mday: 25},
		}
	)
	for n := 1; n <= 10; n++ {
		rules = append(rules, definition.HolidayRule{Name: "대체공휴일", Regions: kr, Mday: n, Function: "kr_substitute_holiday"})
	}
	return rules
}

// krSubstituteOracle is every kr substitute holiday from 2014 to 2050, taken
// from python-holidays 0.109 (holidays.KR).
var krSubstituteOracle = map[int][]string{
	2014: {"2014-09-10"},
	2015: {"2015-09-29"},
	2016: {"2016-02-10"},
	2017: {"2017-01-30", "2017-10-06"},
	2018: {"2018-05-07", "2018-09-26"},
	2019: {"2019-05-06"},
	2020: {"2020-01-27"},
	2021: {"2021-08-16", "2021-10-04", "2021-10-11"},
	2022: {"2022-09-12", "2022-10-10"},
	2023: {"2023-01-24", "2023-05-29"},
	2024: {"2024-02-12", "2024-05-06"},
	2025: {"2025-03-03", "2025-05-06", "2025-10-08"},
	2026: {"2026-03-02", "2026-05-25", "2026-08-17", "2026-10-05"},
	2027: {"2027-02-09", "2027-05-03", "2027-07-19", "2027-08-16", "2027-10-04", "2027-10-11", "2027-12-27"},
	2028: {"2028-10-05"},
	2029: {"2029-05-07", "2029-05-21", "2029-09-24"},
	2030: {"2030-02-05", "2030-05-06"},
	2031: {"2031-03-03"},
	2032: {"2032-05-03", "2032-05-17", "2032-07-19", "2032-08-16", "2032-09-21", "2032-10-04", "2032-10-11", "2032-12-27"},
	2033: {"2033-02-02", "2033-05-02", "2033-07-18", "2033-10-10", "2033-12-26"},
	2034: {"2034-02-21"},
	2035: {"2035-05-07", "2035-09-18"},
	2036: {"2036-01-30", "2036-03-03", "2036-05-06", "2036-10-06", "2036-10-07"},
	2037: {"2037-02-17", "2037-03-02", "2037-08-17", "2037-10-05"},
	2038: {"2038-05-03", "2038-07-19", "2038-08-16", "2038-09-15", "2038-10-04", "2038-10-11", "2038-12-27"},
	2039: {"2039-01-26", "2039-05-02", "2039-05-03", "2039-07-18", "2039-10-04", "2039-10-05", "2039-10-10", "2039-12-26"},
	2040: {"2040-02-14", "2040-05-07"},
	2041: {"2041-05-06"},
	2042: {"2042-03-03", "2042-09-30"},
	2043: {"2043-03-02", "2043-05-18", "2043-08-17", "2043-10-05"},
	2044: {"2044-02-01", "2044-05-02", "2044-05-06", "2044-07-18", "2044-10-10", "2044-12-26"},
	2045: {"2045-09-27"},
	2046: {"2046-05-07", "2046-05-14", "2046-09-17"},
	2047: {"2047-01-28", "2047-05-06", "2047-10-07"},
	2048: {"2048-03-02", "2048-08-17", "2048-10-05"},
	2049: {"2049-05-03", "2049-05-10", "2049-07-19", "2049-08-16", "2049-09-13", "2049-10-04", "2049-10-11", "2049-12-27"},
	2050: {"2050-01-25", "2050-05-02", "2050-05-30", "2050-07-18", "2050-10-10", "2050-12-26"},
}

// krZeroTestMethod is a test-only method that never yields a date.
const krZeroTestMethod = "zz_kr_zero_test"

func init() {
	RegisterMethod(krZeroTestMethod, func(MethodArgs) (time.Time, error) {
		return time.Time{}, nil
	})
}

var _ = Describe("kr_substitute_holiday", func() {
	var fn Method

	BeforeEach(func() {
		var ok bool
		fn, ok = LookupMethod("kr_substitute_holiday")
		Expect(ok).To(BeTrue())
		RegisterCountry("kr", krFixtureRules())
	})

	AfterEach(func() {
		UnregisterCountry("kr")
	})

	nth := func(year, n int) time.Time {
		got, err := fn(MethodArgs{Year: year, Day: n, Region: "kr"})
		Expect(err).NotTo(HaveOccurred())
		return got
	}

	for year := 2014; year <= 2050; year++ {
		year := year
		It(fmt.Sprintf("returns the %d substitute holidays in date order", year), func() {
			var got []string
			for n := 1; n <= 10; n++ {
				d := nth(year, n)
				if d.IsZero() {
					continue
				}
				got = append(got, d.Format(time.DateOnly))
			}
			Expect(got).To(Equal(krSubstituteOracle[year]))
		})
	}

	It("returns zero when the year has fewer substitutes than asked for", func() {
		Expect(nth(2014, 2).IsZero()).To(BeTrue())
	})

	It("returns zero for a position below one", func() {
		Expect(nth(2027, 0).IsZero()).To(BeTrue())
	})

	It("returns zero before substitute holidays began in 2014", func() {
		Expect(nth(2013, 1).IsZero()).To(BeTrue())
	})

	It("propagates an error from computing a peer holiday, naming that holiday", func() {
		_, err := fn(MethodArgs{Year: 2200, Day: 1, Region: "kr"})
		Expect(err).To(HaveOccurred())
		Expect(err.Error()).To(HavePrefix("kr 설날 연휴: "))
	})

	It("lets a substitute land on an informal holiday", func() {
		// Christmas 2027 is a Saturday, so its substitute is Monday 2027-12-27.
		// An informal holiday on that Monday must not push it to Tuesday.
		RegisterCountry("kr", append(krFixtureRules(), definition.HolidayRule{
			Name: "Informal Day", Regions: []string{"kr"}, Month: 12, Mday: 27, Type: definition.Informal,
		}))
		Expect(nth(2027, 7)).To(Equal(time.Date(2027, 12, 27, 0, 0, 0, 0, time.UTC)))
	})

	It("ignores a peer holiday that has no date in the year", func() {
		// Two dateless 설날 rules would otherwise share the zero date and
		// count as an overlap, adding a substitute in year 1.
		zero := definition.HolidayRule{Name: "설날", Regions: []string{"kr"}, Month: 1, Function: krZeroTestMethod}
		RegisterCountry("kr", append(krFixtureRules(), zero, zero))
		Expect(nth(2014, 1)).To(Equal(time.Date(2014, 9, 10, 0, 0, 0, 0, time.UTC)))
		Expect(nth(2014, 2).IsZero()).To(BeTrue())
	})
})
