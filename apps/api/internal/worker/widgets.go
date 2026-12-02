package worker

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/sabbir073/notun-chitro/apps/api/internal/bangla"
	"github.com/sabbir073/notun-chitro/apps/api/internal/prayer"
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

// refreshPrayer computes today's times locally from the latitude/longitude in
// CMS → Settings → উইজেট, so it needs no API key and never fails offline.
func (w *Worker) refreshPrayer(ctx context.Context) error {
	if !w.Settings.Bool(ctx, "w_prayer") {
		return nil
	}
	lat, _ := strconv.ParseFloat(w.Settings.String(ctx, "prayer_lat"), 64)
	lon, _ := strconv.ParseFloat(w.Settings.String(ctx, "prayer_lon"), 64)
	if lat == 0 && lon == 0 {
		lat, lon = 23.8103, 90.4125
	}
	m, ok := prayer.Methods[w.Settings.String(ctx, "prayer_method")]
	if !ok {
		m = prayer.Methods["1"]
	}
	asr := 2.0
	if w.Settings.String(ctx, "prayer_school") == "0" {
		asr = 1
	}
	loc, err := time.LoadLocation("Asia/Dhaka")
	if err != nil {
		loc = time.FixedZone("BST", 6*3600)
	}
	t := prayer.Compute(time.Now().In(loc), lat, lon, loc, m, asr)
	f := func(x time.Time) string { return bangla.Digits(x.Format("3:04")) }
	rows := []map[string]any{
		{"key": "fajr", "label": "ফজর", "value": f(t.Fajr)}, {"key": "sunrise", "label": "সূর্যোদয়", "value": f(t.Sunrise)},
		{"key": "dhuhr", "label": "যোহর", "value": f(t.Dhuhr)}, {"key": "asr", "label": "আসর", "value": f(t.Asr)},
		{"key": "maghrib", "label": "মাগরিব", "value": f(t.Maghrib)}, {"key": "isha", "label": "এশা", "value": f(t.Isha)},
	}
	b, _ := json.Marshal(map[string]any{"city": w.Settings.String(ctx, "prayer_city"), "rows": rows, "date": time.Now().In(loc).Format("2006-01-02")})
	w.DB.Exec(ctx, `INSERT INTO widget_data(key,data,source,fetched_at) VALUES('prayer',$1,'calculated',now())
		ON CONFLICT (key) DO UPDATE SET data=EXCLUDED.data, source='calculated', fetched_at=now()`, b)
	w.Cache.Bump(ctx)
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
