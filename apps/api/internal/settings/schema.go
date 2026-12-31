package settings

// Field types understood by the CMS settings form.
const (
	TText     = "text"
	TTextarea = "textarea"
	TSecret   = "secret" // encrypted at rest, never returned in full
	TBool     = "bool"
	TNumber   = "number"
	TSelect   = "select"
	TColor    = "color"
	TMedia    = "media" // media library id
	TURL      = "url"
	TList     = "list" // newline-separated list
)

type Option struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

type Field struct {
	Key     string   `json:"key"`
	Label   string   `json:"label"`
	Type    string   `json:"type"`
	Help    string   `json:"help,omitempty"`
	Default any      `json:"default,omitempty"`
	Options []Option `json:"options,omitempty"`
	// Public fields are exposed to the public site via /public/bootstrap.
	Public bool `json:"public"`
}

type Group struct {
	Key         string  `json:"key"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Icon        string  `json:"icon"`
	Fields      []Field `json:"fields"`
}

// Schema is the single registry of every configurable value on the platform.
// Add a field here and it automatically appears in CMS → Settings.
var Schema = []Group{
	{
		Key: "general", Title: "সাধারণ", Icon: "home",
		Description: "সাইটের নাম, লোগো, যোগাযোগ ও সামাজিক মাধ্যম",
		Fields: []Field{
			{Key: "site_name", Label: "সাইটের নাম", Type: TText, Default: "আজকের আলোকিত সকাল", Public: true},
			{Key: "site_name_en", Label: "সাইটের ইংরেজি নাম (URL/SEO)", Type: TText, Default: "Ajker Alokito Sokal", Public: true},
			{Key: "tagline", Label: "ট্যাগলাইন", Type: TText, Default: "সত্য প্রকাশে নির্ভীক", Public: true},
			{Key: "site_url", Label: "সাইটের URL", Type: TURL, Default: "https://ajkeralokitosokal.com", Public: true},
			{Key: "logo_media_id", Label: "লোগো", Type: TMedia, Help: "খালি থাকলে ডিফল্ট লোগো দেখাবে", Public: true},
			{Key: "logo_dark_media_id", Label: "ডার্ক মোডের লোগো", Type: TMedia, Help: "খালি থাকলে ডিফল্ট লোগো দেখাবে", Public: true},
			{Key: "favicon_media_id", Label: "ফেভিকন", Type: TMedia, Public: true},
			{Key: "og_default_media_id", Label: "ডিফল্ট শেয়ার ছবি", Type: TMedia, Public: true},
			{Key: "footer_about", Label: "ফুটারের পরিচিতি", Type: TTextarea, Default: "সত্য প্রকাশে নির্ভীক। দেশের প্রতিটি উপজেলা থেকে নির্ভরযোগ্য খবর।", Public: true},
			{Key: "editor_line", Label: "সম্পাদক ও প্রকাশক", Type: TText, Default: "ভারপ্রাপ্ত সম্পাদক: মোখলেছুর রহমান মাসুম · প্রকাশক: সুইটি আক্তার খানম", Public: true},
			{Key: "office_address", Label: "বার্তা ও বাণিজ্যিক কার্যালয়", Type: TTextarea, Default: "বাড়ি নং-১০, রোড নং-০২, সেক্টর নং-০৬ (৫ম তলা), উত্তরা, ঢাকা-১২৩০", Public: true},
			{Key: "phone", Label: "ফোন", Type: TText, Default: "০২ ৪৮৯৫১১৭৮, ০১৭৫৬ ৩২৯ ৪৯৬ · বার্তা বিভাগ: ০১৮৮২২২৫৪৬২", Public: true},
			{Key: "email", Label: "ইমেইল", Type: TText, Default: "dailyalokitosokalnews@gmail.com", Public: true},
			{Key: "ads_email", Label: "বিজ্ঞাপন ইমেইল", Type: TText, Default: "dailyalokitosokalnews@gmail.com", Public: true},
			{Key: "copyright", Label: "কপিরাইট লেখা", Type: TText, Default: "আজকের আলোকিত সকাল · সর্বস্বত্ব সংরক্ষিত", Public: true},
			{Key: "facebook_url", Label: "ফেসবুক পেজ", Type: TURL, Default: "https://www.facebook.com/daily.ajkeralokitosokal/", Public: true},
			{Key: "youtube_url", Label: "ইউটিউব চ্যানেল", Type: TURL, Public: true},
			{Key: "x_url", Label: "এক্স (টুইটার)", Type: TURL, Public: true},
			{Key: "instagram_url", Label: "ইনস্টাগ্রাম", Type: TURL, Public: true},
			{Key: "tiktok_url", Label: "টিকটক", Type: TURL, Public: true},
			{Key: "live_tv_url", Label: "লাইভ টিভি (ইউটিউব লাইভ লিংক)", Type: TURL, Help: "খালি থাকলে লাইভ টিভি পাতায় লাইভ খবরের তালিকা দেখাবে", Public: true},
			{Key: "default_weather_city", Label: "মাস্টহেডে আবহাওয়ার শহর", Type: TText, Default: "ঢাকা", Public: true},
		},
	},
	{
		Key: "appearance", Title: "ডিজাইন ও রং", Icon: "palette",
		Description: "লোগোর রং থেকে নেওয়া থিম। পরিবর্তন সাথে সাথে সাইটে দেখাবে।",
		Fields: []Field{
			{Key: "color_primary", Label: "প্রধান রং (গাঢ় সবুজ)", Type: TColor, Default: "#0B4F27", Public: true},
			{Key: "color_accent", Label: "অ্যাকসেন্ট (লোগো সবুজ)", Type: TColor, Default: "#078A3B", Public: true},
			{Key: "color_breaking", Label: "ব্রেকিং/লাইভ রং (লাল)", Type: TColor, Default: "#E01F26", Public: true},
			{Key: "dark_mode_default", Label: "ডিফল্ট থিম", Type: TSelect, Default: "system", Public: true, Options: []Option{{"system", "ডিভাইস অনুযায়ী"}, {"light", "লাইট"}, {"dark", "ডার্ক"}}},
			{Key: "show_bangla_date", Label: "বঙ্গাব্দ তারিখ দেখান", Type: TBool, Default: true, Public: true},
			{Key: "show_hijri_date", Label: "হিজরি তারিখ দেখান", Type: TBool, Default: true, Public: true},
			{Key: "hijri_adjust_days", Label: "হিজরি তারিখ সমন্বয় (দিন)", Type: TNumber, Default: 0, Help: "চাঁদ দেখা অনুযায়ী -২ থেকে +২", Public: true},
			{Key: "show_trending_bar", Label: "ট্রেন্ডিং বার দেখান", Type: TBool, Default: true, Public: true},
			{Key: "article_font_size", Label: "খবরের লেখার আকার (px)", Type: TNumber, Default: 18, Public: true},
			{Key: "font_heading", Label: "শিরোনামের ফন্ট", Type: TSelect, Default: "noto_serif", Public: true, Options: []Option{{"hind", "Hind Siliguri"}, {"anek", "Anek Bangla"}, {"noto_sans", "Noto Sans Bengali"}, {"noto_serif", "Noto Serif Bengali"}, {"custom", "নিজস্ব ফন্ট (নিচে ফাইলের ঠিকানা দিন)"}}},
			{Key: "font_body", Label: "লেখার ফন্ট", Type: TSelect, Default: "noto_serif", Public: true, Options: []Option{{"hind", "Hind Siliguri"}, {"anek", "Anek Bangla"}, {"noto_sans", "Noto Sans Bengali"}, {"noto_serif", "Noto Serif Bengali"}, {"custom", "নিজস্ব ফন্ট (নিচে ফাইলের ঠিকানা দিন)"}}},
			{Key: "font_custom_url", Label: "নিজস্ব ফন্ট ফাইল (সাধারণ, .woff2)", Type: TText, Default: "", Public: true, Help: "লাইসেন্স করা ফন্টের .woff2 ফাইলের ঠিকানা (https://… অথবা /media/…)। ওপরে “নিজস্ব ফন্ট” বেছে নিলে ব্যবহার হবে।"},
			{Key: "font_custom_bold_url", Label: "নিজস্ব ফন্ট ফাইল (বোল্ড, .woff2)", Type: TText, Default: "", Public: true},
		},
	},
	{
		Key: "seo", Title: "এসইও ও গুগল নিউজ", Icon: "search",
		Fields: []Field{
			{Key: "meta_description", Label: "ডিফল্ট মেটা বিবরণ", Type: TTextarea, Default: "আজকের আলোকিত সকাল — বাংলাদেশ ও বিশ্বের সর্বশেষ খবর", Public: true},
			{Key: "google_news_name", Label: "গুগল নিউজ প্রকাশনার নাম", Type: TText, Default: "আজকের আলোকিত সকাল", Public: true},
			{Key: "google_site_verification", Label: "Google Search Console যাচাই কোড", Type: TText, Public: true},
			{Key: "bing_site_verification", Label: "Bing যাচাই কোড", Type: TText, Public: true},
			{Key: "facebook_app_id_meta", Label: "fb:app_id (শেয়ার কার্ডের জন্য)", Type: TText, Public: true},
			{Key: "robots_extra", Label: "robots.txt অতিরিক্ত লাইন", Type: TTextarea, Public: true},
		},
	},
	{
		Key: "analytics", Title: "অ্যানালিটিক্স", Icon: "chart",
		Fields: []Field{
			{Key: "ga4_measurement_id", Label: "GA4 Measurement ID", Type: TText, Help: "যেমন G-XXXXXXX", Public: true},
			{Key: "ga4_api_secret", Label: "GA4 Measurement Protocol API secret", Type: TSecret},
			{Key: "gtm_id", Label: "Google Tag Manager ID", Type: TText, Public: true},
			{Key: "first_party_stats", Label: "নিজস্ব পাঠক পরিসংখ্যান চালু", Type: TBool, Default: true, Public: true},
		},
	},
	{
		Key: "ads", Title: "বিজ্ঞাপন সেটিংস", Icon: "ad",
		Description: "স্লট ও ব্যানার পরিচালনা করুন 'বিজ্ঞাপন' পাতায়",
		Fields: []Field{
			{Key: "ads_enabled", Label: "বিজ্ঞাপন চালু", Type: TBool, Default: true, Public: true},
			{Key: "adsense_client", Label: "AdSense publisher ID", Type: TText, Help: "ca-pub-XXXXXXXX", Public: true},
			{Key: "gam_network_code", Label: "Google Ad Manager network code", Type: TText, Public: true},
			{Key: "ads_txt", Label: "ads.txt লেখা", Type: TTextarea, Public: true},
			{Key: "sponsored_label", Label: "স্পনসর লেবেল", Type: TText, Default: "স্পনসর্ড", Public: true},
		},
	},
	{
		Key: "ai", Title: "এআই (OpenAI)", Icon: "sparkles",
		Description: "এআই কখনো নিজে প্রকাশ করে না; প্রতিটি পরামর্শ মানুষকে গ্রহণ করতে হয়।",
		Fields: []Field{
			{Key: "openai_api_key", Label: "OpenAI API key", Type: TSecret},
			{Key: "openai_base_url", Label: "API ঠিকানা", Type: TURL, Default: "https://api.openai.com/v1", Help: "OpenAI-সামঞ্জস্যপূর্ণ অন্য সেবা ব্যবহার করলে বদলান"},
			{Key: "openai_model", Label: "টেক্সট মডেল", Type: TText, Default: "gpt-4o-mini"},
			{Key: "openai_tts_model", Label: "TTS মডেল", Type: TText, Default: "gpt-4o-mini-tts"},
			{Key: "openai_tts_voice", Label: "TTS ভয়েস", Type: TText, Default: "alloy"},
			{Key: "openai_monthly_cap_usd", Label: "মাসিক খরচের সীমা (USD)", Type: TNumber, Default: 30, Help: "সীমা ছুঁলে সব এআই ফিচার স্বয়ংক্রিয়ভাবে বন্ধ হবে"},
			{Key: "openai_price_in", Label: "ইনপুট মূল্য (USD / ১০ লাখ টোকেন)", Type: TText, Default: "0.15", Help: "খরচ হিসাবের জন্য; মডেল বদলালে হালনাগাদ করুন"},
			{Key: "openai_price_out", Label: "আউটপুট মূল্য (USD / ১০ লাখ টোকেন)", Type: TText, Default: "0.60"},
			{Key: "openai_tts_price", Label: "TTS মূল্য (USD / ১০০০ অক্ষর)", Type: TText, Default: "0.015"},
			{Key: "ai_cms_helpers", Label: "CMS সহকারী (শিরোনাম, সারসংক্ষেপ, ট্যাগ)", Type: TBool, Default: true},
			{Key: "ai_daily_brief", Label: "এআই ডেইলি ব্রিফ", Type: TBool, Default: true, Public: true},
			{Key: "ai_ask_article", Label: "খবরকে প্রশ্ন করুন", Type: TBool, Default: false, Public: true},
			{Key: "ai_tts", Label: "খবর শুনুন (TTS)", Type: TBool, Default: false, Public: true},
			{Key: "ai_comment_moderation", Label: "মন্তব্যে এআই স্প্যাম স্কোর", Type: TBool, Default: true},
		},
	},
	{
		Key: "cloudflare", Title: "Cloudflare ও ক্যাশ", Icon: "cloud",
		Fields: []Field{
			{Key: "cf_enabled", Label: "প্রকাশের পর Cloudflare purge", Type: TBool, Default: false},
			{Key: "cf_zone_id", Label: "Zone ID", Type: TText},
			{Key: "cf_api_token", Label: "API token (Cache Purge permission)", Type: TSecret},
			{Key: "cache_home_seconds", Label: "প্রথম পাতা edge cache (সেকেন্ড)", Type: TNumber, Default: 60},
			{Key: "cache_section_seconds", Label: "বিভাগ পাতা edge cache (সেকেন্ড)", Type: TNumber, Default: 60},
			{Key: "cache_article_seconds", Label: "খবর পাতা edge cache (সেকেন্ড)", Type: TNumber, Default: 300},
			{Key: "cache_api_seconds", Label: "API Redis cache (সেকেন্ড)", Type: TNumber, Default: 120},
		},
	},
	{
		Key: "social_login", Title: "পাঠক লগইন", Icon: "user",
		Fields: []Field{
			{Key: "reader_login_enabled", Label: "পাঠক লগইন চালু", Type: TBool, Default: true, Public: true},
			{Key: "google_client_id", Label: "Google OAuth client ID", Type: TText, Public: true},
			{Key: "google_client_secret", Label: "Google OAuth client secret", Type: TSecret},
			{Key: "facebook_app_id", Label: "Facebook app ID", Type: TText, Public: true},
			{Key: "facebook_app_secret", Label: "Facebook app secret", Type: TSecret},
		},
	},
	{
		Key: "push", Title: "ওয়েব পুশ", Icon: "bell",
		Fields: []Field{
			{Key: "push_enabled", Label: "ওয়েব পুশ চালু", Type: TBool, Default: false, Public: true},
			{Key: "vapid_public_key", Label: "VAPID public key", Type: TText, Public: true},
			{Key: "vapid_private_key", Label: "VAPID private key", Type: TSecret},
			{Key: "vapid_subject", Label: "VAPID subject (mailto:)", Type: TText, Default: "mailto:dailyalokitosokalnews@gmail.com"},
		},
	},
	{
		Key: "email", Title: "ইমেইল (SMTP)", Icon: "mail",
		Fields: []Field{
			{Key: "smtp_host", Label: "SMTP host", Type: TText},
			{Key: "smtp_port", Label: "SMTP port", Type: TNumber, Default: 587},
			{Key: "smtp_user", Label: "SMTP user", Type: TText},
			{Key: "smtp_password", Label: "SMTP password", Type: TSecret},
			{Key: "smtp_from", Label: "From ঠিকানা", Type: TText, Default: "আজকের আলোকিত সকাল <no-reply@ajkeralokitosokal.com>"},
		},
	},
	{
		Key: "widgets", Title: "উইজেট", Icon: "widgets",
		Description: "উইজেট চালু/বন্ধ ও ডেটার উৎস। ম্যানুয়াল ডেটা 'উইজেট ডেটা' পাতায় দিন।",
		Fields: []Field{
			{Key: "w_prayer", Label: "নামাজের সময়সূচি", Type: TBool, Default: true, Public: true},
			{Key: "prayer_city", Label: "নামাজের সময়ের শহর (দেখানোর নাম)", Type: TText, Default: "ঢাকা", Public: true},
			{Key: "prayer_lat", Label: "অক্ষাংশ (latitude)", Type: TText, Default: "23.8103", Help: "সময় সার্ভারেই হিসাব হয়, কোনো API লাগে না"},
			{Key: "prayer_lon", Label: "দ্রাঘিমাংশ (longitude)", Type: TText, Default: "90.4125"},
			{Key: "prayer_method", Label: "হিসাব পদ্ধতি", Type: TSelect, Default: "1", Options: []Option{{"1", "Karachi (বাংলাদেশে প্রচলিত)"}, {"2", "ISNA"}, {"3", "MWL"}, {"4", "Umm al-Qura"}}},
			{Key: "prayer_school", Label: "মাযহাব", Type: TSelect, Default: "1", Options: []Option{{"1", "হানাফি"}, {"0", "শাফেয়ি"}}},
			{Key: "w_weather", Label: "আবহাওয়া", Type: TBool, Default: true, Public: true},
			{Key: "weather_api_key", Label: "OpenWeatherMap API key", Type: TSecret, Help: "খালি থাকলে Open-Meteo (বিনামূল্যে, কী লাগে না) ব্যবহার হবে"},
			{Key: "weather_cities", Label: "আবহাওয়ার শহর (প্রতি লাইনে: বাংলা নাম|lat|lon)", Type: TList, Default: "ঢাকা|23.8103|90.4125\nচট্টগ্রাম|22.3569|91.7832\nরাজশাহী|24.3745|88.6042\nসিলেট|24.8949|91.8687\nরংপুর|25.7439|89.2752"},
			{Key: "w_gold", Label: "স্বর্ণের দাম", Type: TBool, Default: true, Public: true},
			{Key: "gold_source", Label: "স্বর্ণের দামের উৎস", Type: TSelect, Default: "manual", Options: []Option{{"manual", "ম্যানুয়াল (বাজুস অনুযায়ী)"}}},
			{Key: "w_currency", Label: "মুদ্রা বিনিময় হার", Type: TBool, Default: true, Public: true},
			{Key: "currency_api_key", Label: "ExchangeRate-API key", Type: TSecret, Help: "খালি থাকলে open.er-api.com (বিনামূল্যে) ব্যবহার হবে"},
			{Key: "currency_list", Label: "মুদ্রা (প্রতি লাইনে: কোড|বাংলা নাম)", Type: TList, Default: "USD|মার্কিন ডলার\nEUR|ইউরো\nGBP|পাউন্ড\nSAR|সৌদি রিয়াল\nINR|ভারতীয় রুপি"},
			{Key: "w_dse", Label: "শেয়ারবাজার (DSE)", Type: TBool, Default: false, Public: true},
			{Key: "w_scores", Label: "লাইভ স্কোর", Type: TBool, Default: true, Public: true},
			{Key: "cricket_api_key", Label: "CricketData.org API key", Type: TSecret, Help: "খালি থাকলে ম্যানুয়াল স্কোর দেখাবে"},
			{Key: "w_horoscope", Label: "রাশিফল", Type: TBool, Default: false, Public: true},
		},
	},
	{
		Key: "features", Title: "ফিচার চালু/বন্ধ", Icon: "toggle",
		Fields: []Field{
			{Key: "f_comments", Label: "মন্তব্য", Type: TBool, Default: true, Public: true},
			{Key: "comments_mode", Label: "মন্তব্য মডারেশন", Type: TSelect, Default: "pre", Public: true, Options: []Option{{"pre", "প্রকাশের আগে অনুমোদন"}, {"post", "সাথে সাথে প্রকাশ, পরে পর্যালোচনা"}}},
			{Key: "comments_banned_words", Label: "নিষিদ্ধ শব্দ (প্রতি লাইনে একটি)", Type: TList},
			{Key: "f_my_district", Label: "আমার জেলা", Type: TBool, Default: true, Public: true},
			{Key: "f_polls", Label: "অনলাইন ভোট", Type: TBool, Default: true, Public: true},
			{Key: "f_timeline", Label: "ঘটনাপ্রবাহ টাইমলাইন", Type: TBool, Default: true, Public: true},
			{Key: "f_offline", Label: "অফলাইনে পড়া (PWA)", Type: TBool, Default: true, Public: true},
			{Key: "f_low_data", Label: "লো-ডেটা মোড", Type: TBool, Default: true, Public: true},
			{Key: "f_photocard", Label: "ফটোকার্ড ডাউনলোড", Type: TBool, Default: true, Public: true},
			{Key: "f_transparency", Label: "স্বচ্ছতা বক্স", Type: TBool, Default: true, Public: true},
			{Key: "f_infinite_next", Label: "পরের খবর স্বয়ংক্রিয়ভাবে লোড", Type: TBool, Default: true, Public: true},
			{Key: "f_reading_progress", Label: "পড়ার অগ্রগতি বার", Type: TBool, Default: true, Public: true},
			{Key: "cookie_banner", Label: "কুকি ব্যানার", Type: TBool, Default: true, Public: true},
			{Key: "cookie_text", Label: "কুকি ব্যানারের লেখা", Type: TTextarea, Default: "আমরা অভিজ্ঞতা উন্নত করতে কুকি ব্যবহার করি।", Public: true},
		},
	},
	{
		Key: "media", Title: "মিডিয়া", Icon: "image",
		Fields: []Field{
			{Key: "require_photo_credit", Label: "ছবির ক্রেডিট বাধ্যতামূলক", Type: TBool, Default: true},
			{Key: "watermark_enabled", Label: "ওয়াটারমার্ক চালু", Type: TBool, Default: false, Public: true},
			{Key: "watermark_media_id", Label: "ওয়াটারমার্ক ছবি (PNG)", Type: TMedia},
			{Key: "max_upload_mb", Label: "সর্বোচ্চ আপলোড (MB)", Type: TNumber, Default: 20},
			{Key: "default_credit", Label: "ডিফল্ট ক্রেডিট", Type: TText, Default: "নিজস্ব আলোকচিত্রী"},
		},
	},
	{
		Key: "security", Title: "নিরাপত্তা", Icon: "shield",
		Fields: []Field{
			{Key: "session_hours", Label: "লগইন সেশনের মেয়াদ (ঘণ্টা)", Type: TNumber, Default: 12},
			{Key: "lockout_attempts", Label: "কতবার ভুল পাসওয়ার্ডে লক", Type: TNumber, Default: 5},
			{Key: "lockout_minutes", Label: "লক থাকার সময় (মিনিট)", Type: TNumber, Default: 15},
			{Key: "edit_lock_minutes", Label: "খবর এডিট লকের মেয়াদ (মিনিট)", Type: TNumber, Default: 10},
		},
	},
}

// fieldIndex maps "group.key" and "key" to the field definition.
var fieldIndex = func() map[string]Field {
	m := map[string]Field{}
	for _, g := range Schema {
		for _, f := range g.Fields {
			m[f.Key] = f
		}
	}
	return m
}()

func Lookup(key string) (Field, bool) {
	f, ok := fieldIndex[key]
	return f, ok
}
