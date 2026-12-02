// Package prayer computes daily prayer times locally (no external API), using
// the standard astronomical method used by Islamic Foundation-style timetables.
package prayer

import (
	"math"
	"time"
)

type Method struct{ FajrAngle, IshaAngle float64 }

var Methods = map[string]Method{
	"1": {18, 18},   // University of Islamic Sciences, Karachi (common in Bangladesh)
	"2": {15, 15},   // ISNA
	"3": {18, 17},   // Muslim World League
	"4": {18.5, 90}, // Umm al-Qura (Isha = Maghrib + 90 min)
}

type Times struct{ Fajr, Sunrise, Dhuhr, Asr, Maghrib, Isha time.Time }

func rad(d float64) float64 { return d * math.Pi / 180 }
func deg(r float64) float64 { return r * 180 / math.Pi }
func fix(a, m float64) float64 {
	a = math.Mod(a, m)
	if a < 0 {
		a += m
	}
	return a
}

func sunPosition(jd float64) (decl, eqt float64) {
	d := jd - 2451545.0
	g := fix(357.529+0.98560028*d, 360)
	q := fix(280.459+0.98564736*d, 360)
	l := fix(q+1.915*math.Sin(rad(g))+0.020*math.Sin(rad(2*g)), 360)
	e := 23.439 - 0.00000036*d
	ra := deg(math.Atan2(math.Cos(rad(e))*math.Sin(rad(l)), math.Cos(rad(l)))) / 15
	decl = deg(math.Asin(math.Sin(rad(e)) * math.Sin(rad(l))))
	eqt = q/15 - fix(ra, 24)
	return
}

func julian(y int, m time.Month, d int) float64 {
	yy, mm := float64(y), float64(m)
	if mm <= 2 {
		yy--
		mm += 12
	}
	a := math.Floor(yy / 100)
	b := 2 - a + math.Floor(a/4)
	return math.Floor(365.25*(yy+4716)) + math.Floor(30.6001*(mm+1)) + float64(d) + b - 1524.5
}

// Compute returns prayer times for the given date and place.
// asrFactor is 2 for Hanafi and 1 for Shafi'i.
func Compute(date time.Time, lat, lon float64, loc *time.Location, m Method, asrFactor float64) Times {
	y, mo, d := date.In(loc).Date()
	_, off := time.Date(y, mo, d, 12, 0, 0, 0, loc).Zone()
	tz := float64(off) / 3600
	jd := julian(y, mo, d) - lon/(15*24)

	midDay := func(t float64) float64 {
		_, eqt := sunPosition(jd + t)
		return fix(12-eqt, 24)
	}
	// time at which the sun reaches angle a below the horizon
	angleTime := func(a, t float64, ccw bool) float64 {
		decl, _ := sunPosition(jd + t)
		noon := midDay(t)
		x := (-math.Sin(rad(a)) - math.Sin(rad(decl))*math.Sin(rad(lat))) / (math.Cos(rad(decl)) * math.Cos(rad(lat)))
		x = math.Max(-1, math.Min(1, x))
		v := deg(math.Acos(x)) / 15
		if ccw {
			return noon - v
		}
		return noon + v
	}
	asrTime := func(t float64) float64 {
		decl, _ := sunPosition(jd + t)
		a := -deg(math.Atan(1 / (asrFactor + math.Tan(rad(math.Abs(lat-decl))))))
		return angleTime(a, t, false)
	}
	fajr, sunrise, dhuhr, asr, maghrib, isha := 5.0/24, 6.0/24, 12.0/24, 13.0/24, 18.0/24, 18.0/24
	for i := 0; i < 2; i++ {
		f := angleTime(m.FajrAngle, fajr, true)
		sr := angleTime(0.833, sunrise, true)
		dh := midDay(dhuhr)
		as := asrTime(asr)
		mg := angleTime(0.833, maghrib, false)
		is := angleTime(m.IshaAngle, isha, false)
		fajr, sunrise, dhuhr, asr, maghrib, isha = f/24, sr/24, dh/24, as/24, mg/24, is/24
	}
	adj := tz - lon/15
	toTime := func(dayFrac float64, addMin float64) time.Time {
		h := dayFrac*24 + adj
		sec := int(math.Round(h*3600 + addMin*60))
		return time.Date(y, mo, d, 0, 0, 0, 0, loc).Add(time.Duration(sec) * time.Second)
	}
	t := Times{Fajr: toTime(fajr, 0), Sunrise: toTime(sunrise, 0), Dhuhr: toTime(dhuhr, 1), Asr: toTime(asr, 0), Maghrib: toTime(maghrib, 0), Isha: toTime(isha, 0)}
	if m.IshaAngle >= 60 { // minutes after Maghrib
		t.Isha = t.Maghrib.Add(time.Duration(m.IshaAngle) * time.Minute)
	}
	return t
}
