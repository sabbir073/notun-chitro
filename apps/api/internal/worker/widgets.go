package worker

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/sabbir073/notun-chitro/apps/api/internal/bangla"
)

var weatherCodes = map[int]string{0: "রোদ", 1: "পরিষ্কার", 2: "আংশিক মেঘলা", 3: "মেঘলা", 45: "কুয়াশা", 48: "কুয়াশা", 51: "গুঁড়ি বৃষ্টি", 53: "গুঁড়ি বৃষ্টি", 55: "গুঁড়ি বৃষ্টি",
	61: "বৃষ্টি", 63: "বৃষ্টি", 65: "ভারী বৃষ্টি", 80: "বৃষ্টি", 81: "বৃষ্টি", 82: "ভারী বৃষ্টি", 95: "বজ্রঝড়", 96: "বজ্রঝড়", 99: "বজ্রঝড়"}

func (w *Worker) refreshWeather(ctx context.Context) error {
	if !w.Settings.Bool(ctx, "w_weather") {
		return nil
	}
	rows := []map[string]any{}
	for _, line := range strings.Split(w.Settings.String(ctx, "weather_cities"), "\n") {
		p := strings.Split(strings.TrimSpace(line), "|")
		if len(p) != 3 {
			continue
		}
		var res struct {
			Current struct {
				Temp float64 `json:"temperature_2m"`
				Code int     `json:"weather_code"`
			} `json:"current"`
		}
		url := fmt.Sprintf("https://api.open-meteo.com/v1/forecast?latitude=%s&longitude=%s&current=temperature_2m,weather_code&timezone=Asia%%2FDhaka", p[1], p[2])
		if err := w.getJSON(ctx, url, &res); err != nil {
			return err
		}
		cond := weatherCodes[res.Current.Code]
		temp := bangla.Digits(strconv.Itoa(int(res.Current.Temp + 0.5)))
		rows = append(rows, map[string]any{"label": p[0], "value": temp + "° · " + cond, "temp": temp, "condition": cond})
	}
	if len(rows) > 0 {
		w.saveWidget(ctx, "weather", "open-meteo", map[string]any{"rows": rows})
	}
	return nil
}

var prayerNames = [][2]string{{"Fajr", "ফজর"}, {"Sunrise", "সূর্যোদয়"}, {"Dhuhr", "যোহর"}, {"Asr", "আসর"}, {"Maghrib", "মাগরিব"}, {"Isha", "এশা"}}

func to12(hm string) string {
	t, err := time.Parse("15:04", strings.Fields(hm)[0])
	if err != nil {
		return hm
	}
	return bangla.Digits(t.Format("3:04"))
}

func (w *Worker) refreshPrayer(ctx context.Context) error {
	if !w.Settings.Bool(ctx, "w_prayer") {
		return nil
	}
	city := w.Settings.String(ctx, "prayer_city")
	method := w.Settings.String(ctx, "prayer_method")
	school := w.Settings.String(ctx, "prayer_school")
	var res struct {
		Data struct {
			Timings map[string]string `json:"timings"`
		} `json:"data"`
	}
	url := fmt.Sprintf("https://api.aladhan.com/v1/timingsByCity?city=%s&country=Bangladesh&method=%s&school=%s", city, method, school)
	if err := w.getJSON(ctx, url, &res); err != nil {
		return err
	}
	rows := []map[string]any{}
	for _, n := range prayerNames {
		if v, ok := res.Data.Timings[n[0]]; ok {
			rows = append(rows, map[string]any{"key": strings.ToLower(n[0]), "label": n[1], "value": to12(v)})
		}
	}
	w.saveWidget(ctx, "prayer", "aladhan", map[string]any{"city": city, "rows": rows})
	return nil
}

func (w *Worker) refreshCurrency(ctx context.Context) error {
	if !w.Settings.Bool(ctx, "w_currency") {
		return nil
	}
	var res struct {
		Rates map[string]float64 `json:"rates"`
		Conv  map[string]float64 `json:"conversion_rates"`
	}
	url := "https://open.er-api.com/v6/latest/BDT"
	if key := w.Settings.String(ctx, "currency_api_key"); key != "" {
		url = "https://v6.exchangerate-api.com/v6/" + key + "/latest/BDT"
	}
	if err := w.getJSON(ctx, url, &res); err != nil {
		return err
	}
	rates := res.Rates
	if rates == nil {
		rates = res.Conv
	}
	rows := []map[string]any{}
	for _, line := range strings.Split(w.Settings.String(ctx, "currency_list"), "\n") {
		p := strings.Split(strings.TrimSpace(line), "|")
		if len(p) != 2 {
			continue
		}
		r := rates[strings.ToUpper(p[0])]
		if r <= 0 {
			continue
		}
		rows = append(rows, map[string]any{"code": p[0], "label": p[1], "value": bangla.Digits(fmt.Sprintf("%.2f", 1/r))})
	}
	if len(rows) > 0 {
		w.saveWidget(ctx, "currency", "exchange-rate-api", map[string]any{"unit": "টাকায়", "rows": rows})
	}
	return nil
}
