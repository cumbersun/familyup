package family

import (
	"testing"
	"time"
)

func TestAgeProfilePrecision(t *testing.T) {
	date := func(input string) time.Time {
		t.Helper()
		result, err := time.Parse(time.DateOnly, input)
		if err != nil {
			t.Fatal(err)
		}
		return result
	}
	for _, tc := range []struct {
		name, kind, asOf, birth, today string
		years, min, max                int
		allowed                        bool
	}{
		{"reported inclusive lower limit", completedYears, "2026-03-01", "", "2026-03-01", 3, 3, 3, true},
		{"reported age crosses upper limit", completedYears, "2026-03-01", "", "2026-04-01", 6, 6, 7, false},
		{"reported age advances", completedYears, "2026-03-01", "", "2027-03-01", 2, 3, 3, true},
		{"birth month crosses lower limit", birthMonth, "2026-03-15", "2023-03-01", "2026-03-15", 3, 2, 3, false},
		{"birth month after lower limit", birthMonth, "2026-03-15", "2023-03-01", "2026-04-01", 3, 3, 3, true},
		{"birth month crosses upper limit", birthMonth, "2026-03-15", "2019-03-01", "2026-03-15", 7, 6, 7, false},
		{"estimated does not infer birthday", estimatedYears, "2026-03-01", "", "2027-03-01", 4, 0, 0, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var birth time.Time
			if tc.birth != "" {
				birth = date(tc.birth)
			}
			result := ageProfile(tc.kind, tc.years, date(tc.asOf), birth, date(tc.today))
			if result.PersonalizedGuidanceAllowed != tc.allowed {
				t.Fatalf("unexpected guidance eligibility: %+v", result)
			}
			if tc.kind == estimatedYears {
				if result.AgeMinYears != nil || result.AgeMaxYears != nil || result.AgeYears != tc.years {
					t.Fatalf("estimated age unexpectedly has derived bounds: %+v", result)
				}
				return
			}
			if result.AgeMinYears == nil || result.AgeMaxYears == nil ||
				*result.AgeMinYears != tc.min || *result.AgeMaxYears != tc.max {
				t.Fatalf("want ages %d–%d, got %+v", tc.min, tc.max, result)
			}
		})
	}
}
