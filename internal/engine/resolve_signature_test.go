package engine

import (
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/holidays/go-holidays/internal/definition"
)

// A holiday may be defined across several rules, for example one rule per group
// of sub-regions. Rules that land on the same date under the same name are one
// holiday, whose regions are the union of theirs.
var _ = Describe("ResolveYear merging", func() {
	var june19 = time.Date(2020, 6, 19, 0, 0, 0, 0, time.UTC)

	AfterEach(func() {
		UnregisterCountry("zz")
	})

	It("keeps same-named rules that fall on different dates apart", func() {
		RegisterCountry("zz", []definition.HolidayRule{
			{Name: "Labour Day", Regions: []string{"zz_west"}, Month: 3, Wday: 1, Week: 1},
			{Name: "Labour Day", Regions: []string{"zz_east"}, Month: 10, Wday: 1, Week: 1},
		})

		got, err := ResolveYear(2020, ResolveOptions{Regions: []string{"zz_"}})
		Expect(err).NotTo(HaveOccurred())
		Expect(got).To(Equal([]Resolved{
			{Date: time.Date(2020, 3, 2, 0, 0, 0, 0, time.UTC), Name: "Labour Day", Regions: []string{"zz_west"}},
			{Date: time.Date(2020, 10, 5, 0, 0, 0, 0, time.UTC), Name: "Labour Day", Regions: []string{"zz_east"}},
		}))
	})

	It("merges regions in first-seen order without repeats, at the first rule's position", func() {
		RegisterCountry("zz", []definition.HolidayRule{
			{Name: "Example Day", Regions: []string{"zz"}, ExcludedRegions: []string{"zz_a"}, Month: 6, Mday: 19, Wday: -1},
			{Name: "Other Day", Regions: []string{"zz"}, Month: 6, Mday: 19, Wday: -1},
			{Name: "Example Day", Regions: []string{"zz_a", "zz"}, Month: 6, Mday: 19, Wday: -1},
			{Name: "Example Day", Regions: []string{"zz_b"}, Month: 6, Wday: 5, Week: 3},
		})

		got, err := ResolveYear(2020, ResolveOptions{Regions: []string{"zz_"}})
		Expect(err).NotTo(HaveOccurred())
		Expect(got).To(Equal([]Resolved{
			{Date: june19, Name: "Example Day", Regions: []string{"zz", "zz_a", "zz_b"}},
			{Date: june19, Name: "Other Day", Regions: []string{"zz"}},
		}))
	})

	It("leaves the registered rules' own regions untouched", func() {
		shared := append(make([]string, 0, 4), "zz")
		RegisterCountry("zz", []definition.HolidayRule{
			{Name: "Example Day", Regions: shared, Month: 6, Mday: 19, Wday: -1},
			{Name: "Example Day", Regions: []string{"zz_a"}, Month: 6, Mday: 19, Wday: -1},
		})

		_, err := ResolveYear(2020, ResolveOptions{Regions: []string{"zz_"}})
		Expect(err).NotTo(HaveOccurred())
		Expect(shared[:2]).To(Equal([]string{"zz", ""}))
	})

	It("compares the observed date, not the calendar date", func() {
		RegisterCountry("zz", []definition.HolidayRule{
			{Name: "Example Day", Regions: []string{"zz_a"}, Month: 6, Mday: 20, Wday: -1, Observed: "to_monday_if_weekend"},
			{Name: "Example Day", Regions: []string{"zz_b"}, Month: 6, Mday: 20, Wday: -1},
			{Name: "Example Day", Regions: []string{"zz_c"}, Month: 6, Mday: 22, Wday: -1},
		})

		got, err := ResolveYear(2020, ResolveOptions{Regions: []string{"zz_"}, Observed: true})
		Expect(err).NotTo(HaveOccurred())
		Expect(got).To(Equal([]Resolved{
			{Date: time.Date(2020, 6, 22, 0, 0, 0, 0, time.UTC), Name: "Example Day", Regions: []string{"zz_a", "zz_c"}},
			{Date: time.Date(2020, 6, 20, 0, 0, 0, 0, time.UTC), Name: "Example Day", Regions: []string{"zz_b"}},
		}))
	})

	DescribeTable("reports a merged holiday as informal only when every rule is",
		func(first, second definition.HolidayType, want bool) {
			RegisterCountry("zz", []definition.HolidayRule{
				{Name: "Example Day", Regions: []string{"zz_a"}, Month: 6, Mday: 19, Wday: -1, Type: first},
				{Name: "Example Day", Regions: []string{"zz_b"}, Month: 6, Mday: 19, Wday: -1, Type: second},
			})

			got, err := ResolveYear(2020, ResolveOptions{Regions: []string{"zz_"}, Informal: true})
			Expect(err).NotTo(HaveOccurred())
			Expect(got).To(Equal([]Resolved{
				{Date: june19, Name: "Example Day", Regions: []string{"zz_a", "zz_b"}, Informal: want},
			}))
		},
		Entry("informal then formal", definition.Informal, definition.Formal, false),
		Entry("formal then informal", definition.Formal, definition.Informal, false),
		Entry("both informal", definition.Informal, definition.Informal, true),
	)
})
