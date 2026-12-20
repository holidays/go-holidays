package calc_test

import (
	"time"

	"github.com/holidays/go-holidays/internal/calc"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// The first day of every month, from hebcal.com.
var _ = DescribeTable("HebrewToGregorian",
	func(hebrewYear int, monthStarts map[int]string) {
		for month, want := range monthStarts {
			got := calc.HebrewToGregorian(hebrewYear, month, 1)
			Expect(got.Format(time.DateOnly)).To(Equal(want), "month %d", month)
		}
	},
	Entry("a leap year with a short Heshvan and Kislev", 5784, map[int]string{
		7:  "2023-09-16",
		8:  "2023-10-16",
		9:  "2023-11-14",
		10: "2023-12-13",
		11: "2024-01-11",
		12: "2024-02-10",
		13: "2024-03-11",
		1:  "2024-04-09",
		2:  "2024-05-09",
		3:  "2024-06-07",
		4:  "2024-07-07",
		5:  "2024-08-05",
		6:  "2024-09-04",
	}),
	Entry("an ordinary year with a long Heshvan and Kislev", 5785, map[int]string{
		7:  "2024-10-03",
		8:  "2024-11-02",
		9:  "2024-12-02",
		10: "2025-01-01",
		11: "2025-01-30",
		12: "2025-03-01",
		1:  "2025-03-30",
		2:  "2025-04-29",
		3:  "2025-05-28",
		4:  "2025-06-27",
		5:  "2025-07-26",
		6:  "2025-08-25",
	}),
)

// Keeping 5745 as is would make it 356 days long, and the year before 5766
// 382. Neither is a possible length, so Rosh Hashanah moves by two days and by
// one.
var _ = DescribeTable("HebrewToGregorian postpones Rosh Hashanah to avoid impossible year lengths",
	func(hebrewYear int, want string) {
		Expect(calc.HebrewToGregorian(hebrewYear, 7, 1).Format(time.DateOnly)).To(Equal(want))
	},
	Entry("by two days", 5745, "1984-09-27"),
	Entry("by one day", 5766, "2005-10-04"),
)
