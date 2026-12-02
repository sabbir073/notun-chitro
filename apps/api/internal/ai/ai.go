// Package ai talks to the OpenAI API with the key, models and monthly spend
// cap configured in CMS → Settings. Nothing here publishes on its own.
package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/sabbir073/notun-chitro/apps/api/internal/settings"
)

type Client struct {
	DB       *pgxpool.Pool
	Settings *settings.Service
	HTTP     *http.Client
}

func New(db *pgxpool.Pool, st *settings.Service) *Client {
	return &Client{DB: db, Settings: st, HTTP: &http.Client{Timeout: 90 * time.Second}}
}

var (
	ErrNoKey = errors.New("OpenAI API key দেওয়া হয়নি (সেটিংস → এআই)")
	ErrCap   = errors.New("এ মাসের এআই খরচের সীমা শেষ হয়েছে। সেটিংস থেকে সীমা বাড়ান।")
)

func (c *Client) floatSetting(ctx context.Context, key string, def float64) float64 {
	f, err := strconv.ParseFloat(strings.TrimSpace(c.Settings.String(ctx, key)), 64)
	if err != nil || f < 0 {
		return def
	}
	return f
}

// SpentThisMonth returns the recorded spend in USD for the current calendar month (Dhaka time).
func (c *Client) SpentThisMonth(ctx context.Context) float64 {
	var f float64
	c.DB.QueryRow(ctx, `SELECT coalesce(sum(cost_usd),0)::float8 FROM ai_usage WHERE at >= date_trunc('month', now() AT TIME ZONE 'Asia/Dhaka') AT TIME ZONE 'Asia/Dhaka'`).Scan(&f)
	return f
}

func (c *Client) Cap(ctx context.Context) float64 { return c.floatSetting(ctx, "openai_monthly_cap_usd", 30) }

// Ready reports whether a call may be made now.
func (c *Client) Ready(ctx context.Context) error {
	if c.Settings.String(ctx, "openai_api_key") == "" {
		return ErrNoKey
	}
	if limit := c.Cap(ctx); limit > 0 && c.SpentThisMonth(ctx) >= limit {
		return ErrCap
	}
	return nil
}

func (c *Client) base(ctx context.Context) string {
	b := strings.TrimRight(strings.TrimSpace(c.Settings.String(ctx, "openai_base_url")), "/")
	if b == "" {
		b = "https://api.openai.com/v1"
	}
	return b
}

func (c *Client) record(feature, model string, in, out int, cost float64, userID int64) {
	var uid *int64
	if userID > 0 {
		uid = &userID
	}
	c.DB.Exec(context.Background(), `INSERT INTO ai_usage(feature,model,tokens_in,tokens_out,cost_usd,user_id) VALUES($1,$2,$3,$4,$5,$6)`, feature, model, in, out, cost, uid)
}

func (c *Client) post(ctx context.Context, path string, body any) (*http.Response, error) {
	b, _ := json.Marshal(body)
	req, err := http.NewRequestWithContext(ctx, "POST", c.base(ctx)+path, bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.Settings.String(ctx, "openai_api_key"))
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, fmt.Errorf("OpenAI সংযোগ ব্যর্থ: %w", err)
	}
	if resp.StatusCode >= 300 {
		defer resp.Body.Close()
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 2000))
		var e struct {
			Error struct {
				Message string `json:"message"`
			} `json:"error"`
		}
		json.Unmarshal(raw, &e)
		msg := e.Error.Message
		if msg == "" {
			msg = string(raw)
		}
		return nil, fmt.Errorf("OpenAI HTTP %d: %s", resp.StatusCode, msg)
	}
	return resp, nil
}

// Chat runs one completion. With jsonMode the model must answer with a JSON object.
func (c *Client) Chat(ctx context.Context, feature, system, user string, jsonMode bool, maxTokens int, userID int64) (string, error) {
	if err := c.Ready(ctx); err != nil {
		return "", err
	}
	model := c.Settings.String(ctx, "openai_model")
	if model == "" {
		model = "gpt-4o-mini"
	}
	body := map[string]any{
		"model":                 model,
		"messages":              []map[string]string{{"role": "system", "content": system}, {"role": "user", "content": user}},
		"max_completion_tokens": maxTokens,
	}
	if jsonMode {
		body["response_format"] = map[string]string{"type": "json_object"}
	}
	resp, err := c.post(ctx, "/chat/completions", body)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	var out struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
		Usage struct {
			PromptTokens     int `json:"prompt_tokens"`
			CompletionTokens int `json:"completion_tokens"`
		} `json:"usage"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(&out); err != nil || len(out.Choices) == 0 {
		return "", errors.New("OpenAI থেকে উত্তর পড়া যায়নি")
	}
	cost := float64(out.Usage.PromptTokens)/1e6*c.floatSetting(ctx, "openai_price_in", 0.15) + float64(out.Usage.CompletionTokens)/1e6*c.floatSetting(ctx, "openai_price_out", 0.60)
	c.record(feature, model, out.Usage.PromptTokens, out.Usage.CompletionTokens, cost, userID)
	return strings.TrimSpace(out.Choices[0].Message.Content), nil
}

// ChatJSON runs Chat in JSON mode and decodes the answer into v.
func (c *Client) ChatJSON(ctx context.Context, feature, system, user string, maxTokens int, userID int64, v any) error {
	s, err := c.Chat(ctx, feature, system, user, true, maxTokens, userID)
	if err != nil {
		return err
	}
	if err := json.Unmarshal([]byte(s), v); err != nil {
		return errors.New("এআই উত্তরটি সঠিক ফরম্যাটে আসেনি, আবার চেষ্টা করুন")
	}
	return nil
}

// Speech turns text into MP3 audio. Long text is sent in parts and joined.
func (c *Client) Speech(ctx context.Context, text string) ([]byte, error) {
	if err := c.Ready(ctx); err != nil {
		return nil, err
	}
	model := c.Settings.String(ctx, "openai_tts_model")
	if model == "" {
		model = "gpt-4o-mini-tts"
	}
	voice := c.Settings.String(ctx, "openai_tts_voice")
	if voice == "" {
		voice = "alloy"
	}
	var audio bytes.Buffer
	chars := 0
	for _, part := range SplitText(text, 3000) {
		resp, err := c.post(ctx, "/audio/speech", map[string]any{"model": model, "voice": voice, "input": part, "response_format": "mp3"})
		if err != nil {
			return nil, err
		}
		_, err = io.Copy(&audio, io.LimitReader(resp.Body, 30<<20))
		resp.Body.Close()
		if err != nil {
			return nil, err
		}
		chars += len([]rune(part))
	}
	c.record("tts", model, chars, 0, float64(chars)/1000*c.floatSetting(ctx, "openai_tts_price", 0.015), 0)
	return audio.Bytes(), nil
}

// SplitText breaks text at sentence ends into parts of at most max runes.
func SplitText(text string, max int) []string {
	out := []string{}
	cur := []rune{}
	flush := func() {
		if s := strings.TrimSpace(string(cur)); s != "" {
			out = append(out, s)
		}
		cur = cur[:0]
	}
	for _, sentence := range strings.SplitAfter(text, "।") {
		r := []rune(sentence)
		for len(r) > max {
			flush()
			out = append(out, string(r[:max]))
			r = r[max:]
		}
		if len(cur)+len(r) > max {
			flush()
		}
		cur = append(cur, r...)
	}
	flush()
	return out
}
