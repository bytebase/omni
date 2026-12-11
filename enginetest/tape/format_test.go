package tape

import (
	"testing"
	"time"
)

func TestTimesOfAnyYearRoundTrip(t *testing.T) {
	plus14 := time.FixedZone("", 14*3600)
	for _, want := range []time.Time{
		time.Date(2026, 3, 4, 5, 6, 7, 891000000, time.UTC),
		time.Date(-4712, 1, 1, 10, 20, 30, 0, time.UTC),
		time.Date(-1, 2, 28, 0, 0, 0, 500, plus14),
		time.Date(0, 2, 29, 0, 0, 0, 0, time.UTC),
		time.Date(12345, 6, 15, 0, 0, 0, 0, time.UTC),
	} {
		v, err := fromDriver(want)
		if err != nil {
			t.Fatal(err)
		}
		back, err := v.driver()
		if err != nil {
			t.Errorf("%s: %v", v.text, err)
			continue
		}
		if got := back.(time.Time); !got.Equal(want) || got.Format(time.RFC3339Nano) != v.text {
			t.Errorf("%s came back as %s", v.text, got.Format(time.RFC3339Nano))
		}
	}
}
