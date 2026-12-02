package prayer

import (
	"testing"
	"time"
)

func TestDhaka(t *testing.T) {
	loc := time.FixedZone("BST", 6*3600)
	tm := Compute(time.Date(2026, 12, 2, 0, 0, 0, 0, loc), 23.8103, 90.4125, loc, Methods["1"], 2)
	got := []string{tm.Fajr.Format("15:04"), tm.Sunrise.Format("15:04"), tm.Dhuhr.Format("15:04"), tm.Asr.Format("15:04"), tm.Maghrib.Format("15:04"), tm.Isha.Format("15:04")}
	t.Log(got)
	// Published Dhaka timetable for early December: Fajr ≈05:05, Sunrise ≈06:24, Dhuhr ≈11:48, Asr(Hanafi) ≈15:35, Maghrib ≈17:11, Isha ≈18:31
	check := func(name string, v time.Time, h, m int) {
		want := time.Date(2026, 12, 2, h, m, 0, 0, loc)
		if d := v.Sub(want); d > 5*time.Minute || d < -5*time.Minute {
			t.Errorf("%s = %s, want about %02d:%02d", name, v.Format("15:04"), h, m)
		}
	}
	check("fajr", tm.Fajr, 5, 5)
	check("sunrise", tm.Sunrise, 6, 24)
	check("dhuhr", tm.Dhuhr, 11, 48)
	check("asr", tm.Asr, 15, 35)
	check("maghrib", tm.Maghrib, 17, 11)
	check("isha", tm.Isha, 18, 31)
}
