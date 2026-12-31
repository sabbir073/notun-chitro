package db

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"log/slog"
	"math"
	"math/rand"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Uploader stores bytes and returns the object key.
type Uploader func(ctx context.Context, data []byte, filename string) (string, error)

var demoHeadlines = map[string][]string{
	"national":      {"উত্তরাঞ্চলে শৈত্যপ্রবাহের শঙ্কা, ১২ জেলায় শীতবস্ত্র বিতরণ শুরু করছে প্রশাসন", "পদ্মা সেতুতে রেলের দ্বিতীয় লাইনের কাজ শুরু হচ্ছে জানুয়ারিতে", "সরকারি চাকরিতে আবেদনের বয়সসীমা নিয়ে নতুন প্রজ্ঞাপন", "ঢাকার ৫০টি মোড়ে বসছে স্মার্ট সিগন্যাল", "বিদ্যুৎ বিল অনলাইনে পরিশোধে নতুন অ্যাপ", "উপকূলে ১০টি নতুন সাইক্লোন শেল্টার নির্মাণ", "মেট্রোরেলের সময় বাড়ল, রাত ১১টা পর্যন্ত চলবে"},
	"politics":      {"নির্বাচন কমিশনের সঙ্গে দলগুলোর সংলাপ শুরু সোমবার", "স্থানীয় সরকার নির্বাচনের সম্ভাব্য সময় ঘোষণা", "সংসদের শীতকালীন অধিবেশন বসছে ১৫ ডিসেম্বর", "তরুণ ভোটারদের নিয়ে নতুন জরিপের ফল প্রকাশ"},
	"economy":       {"রেমিট্যান্সে নতুন রেকর্ড, নভেম্বরে এল ২৯৮ কোটি ডলার", "নভেম্বরে রপ্তানি আয় বেড়েছে ৯ শতাংশ", "ডলারের দাম স্থিতিশীল, রিজার্ভ ২৬ বিলিয়নের ঘরে", "শেয়ারবাজারে টানা তৃতীয় দিন সূচকের উত্থান", "সোনার দাম ভরিতে কমল ১ হাজার ৫০ টাকা"},
	"country":       {"ঢাকা-কক্সবাজার রুটে নতুন দুটি ট্রেন চালুর ঘোষণা", "নেত্রকোনায় হাওরে বোরো আবাদের প্রস্তুতি শুরু", "কলমাকান্দায় পাহাড়ি ঢলে ভাঙা সেতু মেরামতের দাবি", "দুর্গাপুরে সাদা মাটির পাহাড় দেখতে পর্যটকের ভিড়", "রংপুরে তাপমাত্রা নামল ৯ ডিগ্রিতে"},
	"international": {"জলবায়ু সম্মেলনে ক্ষতিপূরণ তহবিল নিয়ে সমঝোতার আভাস", "মালয়েশিয়ায় শ্রমবাজার আবার খোলার আলোচনা", "মধ্যপ্রাচ্যে যুদ্ধবিরতি আলোচনায় নতুন প্রস্তাব", "জাপানে নতুন ভিসা নীতিতে সুবিধা পাবেন দক্ষ কর্মীরা"},
	"sports":        {"বিশ্বকাপ বাছাই: শেষ মুহূর্তের গোলে জয় পেল বাংলাদেশ", "বিপিএলের নিলামে সবচেয়ে দামি ক্রিকেটার কে", "নারী ফুটবল দলের নতুন কোচ ঘোষণা", "এশিয়ান গেমসের জন্য ৮০ সদস্যের দল"},
	"entertainment": {"নতুন সিনেমার শুটিং শুরু করলেন জনপ্রিয় নির্মাতা", "ঢাকা আন্তর্জাতিক চলচ্চিত্র উৎসব জানুয়ারিতে", "ওটিটিতে এ সপ্তাহে মুক্তি পাচ্ছে যে সিরিজগুলো", "শীতের সন্ধ্যায় শিল্পকলায় লোকগানের আসর"},
	"opinion":       {"শীতার্ত মানুষের পাশে দাঁড়ানোর এখনই সময়", "শিক্ষাক্রম বদলের আগে শিক্ষককে প্রস্তুত করুন", "স্থানীয় সরকার শক্তিশালী না হলে উন্নয়ন টেকসই হবে না", "তরুণদের প্রযুক্তি দক্ষতায় বিনিয়োগই ভবিষ্যৎ"},
	"law-courts":    {"নদী দূষণকারী ১৭ কারখানার বিরুদ্ধে আদালতের কঠোর নির্দেশ", "স্থানীয় সরকার নির্বাচন: প্রার্থী তালিকা চূড়ান্ত", "সাইবার নিরাপত্তা আইনের তিন ধারা বাতিল"},
	"crime":         {"রাজধানীতে ছিনতাইকারী চক্রের পাঁচ সদস্য গ্রেপ্তার", "অনলাইন প্রতারণায় খোয়া গেল ১২ লাখ টাকা", "সীমান্তে মাদকসহ দুজন আটক", "জাল নোটের কারখানার সন্ধান"},
	"probash":       {"ইতালিতে বাংলাদেশি কমিউনিটির শীত উৎসব", "মালয়েশিয়ায় নতুন কর্মী নিয়োগ শুরু", "সৌদিতে প্রবাসীদের জন্য হেল্পডেস্ক", "দুবাইয়ে বাংলা বইমেলা"},
	"education":     {"এসএসসির ফরম পূরণ শুরু ১০ ডিসেম্বর", "বিশ্ববিদ্যালয় ভর্তি পরীক্ষার নতুন সূচি", "প্রাথমিকে নতুন শিক্ষক নিয়োগের বিজ্ঞপ্তি", "প্রাথমিকের বার্ষিক পরীক্ষার ফল ২৪ ডিসেম্বর"},
	"health":        {"ডেঙ্গুতে আরও তিনজনের মৃত্যু, হাসপাতালে ৪১২", "শীতে শিশুর নিউমোনিয়া: কখন হাসপাতালে নেবেন", "সরকারি হাসপাতালে বিনা মূল্যে টিকা কর্মসূচি"},
	"lifestyle":     {"শীতের পিঠার সহজ রেসিপি", "শীতে ত্বকের যত্নে পাঁচ পরামর্শ", "ঘর গরম রাখার সাশ্রয়ী উপায়"},
	"technology":    {"দেশে ফাইভজি সেবা বাড়ছে আরও ২০ শহরে", "স্মার্টফোনের ব্যাটারি ভালো রাখার উপায়", "তরুণ উদ্যোক্তাদের জন্য স্টার্টআপ তহবিল"},
	"religion":      {"শীতকালে অজু ও নামাজের মাসআলা", "বিশ্ব ইজতেমার প্রস্তুতি শুরু", "জাকাত ফান্ডে নতুন উদ্যোগ"},
	"literature":    {"বইমেলার স্টল বরাদ্দের আবেদন শুরু", "তরুণ কবিদের নিয়ে সাহিত্য সম্মেলন"},
	"jobs":          {"ব্যাংকে ৫০০ কর্মকর্তা নিয়োগ", "সরকারি দপ্তরে শূন্য পদে নিয়োগ বিজ্ঞপ্তি"},
	"agriculture":   {"কৃষকের মুখে আমন কাটার গল্প", "সরিষা চাষে নতুন জাত"},
	"feature":       {"হাওরের জীবন: শীতের শুরুতে যেভাবে বদলে যায় কৃষকের দিন", "কুয়াশার চাদরে মোড়া ভোরের ঢাকা"},
}

var palette = []color.RGBA{{11, 79, 39, 255}, {7, 138, 59, 255}, {74, 82, 98, 255}, {33, 64, 110, 255}, {120, 90, 40, 255}, {90, 40, 60, 255}}

func placeholderJPEG(seed int) []byte {
	w, h := 1200, 675
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	c1 := palette[seed%len(palette)]
	c2 := palette[(seed+3)%len(palette)]
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			t := float64(x+y) / float64(w+h)
			img.Set(x, y, color.RGBA{uint8(float64(c1.R)*(1-t) + float64(c2.R)*t), uint8(float64(c1.G)*(1-t) + float64(c2.G)*t), uint8(float64(c1.B)*(1-t) + float64(c2.B)*t), 255})
		}
	}
	var buf bytes.Buffer
	jpeg.Encode(&buf, img, &jpeg.Options{Quality: 70})
	return buf.Bytes()
}

// SeedDemo fills an empty database with sample Bangla stories so the site can
// be reviewed on Docker Desktop. It never runs when articles already exist.
func SeedDemo(ctx context.Context, db *pgxpool.Pool, upload Uploader) error {
	var n int
	db.QueryRow(ctx, `SELECT count(*) FROM articles`).Scan(&n)
	if n > 0 {
		return nil
	}
	var adminID int64
	db.QueryRow(ctx, `SELECT id FROM staff_users ORDER BY id LIMIT 1`).Scan(&adminID)
	mediaIDs := []int64{}
	for i := 0; i < len(palette); i++ {
		key, err := upload(ctx, placeholderJPEG(i), "demo.jpg")
		if err != nil {
			return fmt.Errorf("demo image: %w", err)
		}
		var id int64
		db.QueryRow(ctx, `INSERT INTO media(object_key,kind,mime,size_bytes,width,height,title,caption,credit,uploaded_by) VALUES($1,'image','image/jpeg',0,1200,675,'ডেমো ছবি','ডেমো ছবি: ক্যাপশন এখানে','নিজস্ব আলোকচিত্রী',$2) RETURNING id`, key, adminID).Scan(&id)
		mediaIDs = append(mediaIDs, id)
	}
	var eventID int
	db.QueryRow(ctx, `INSERT INTO tags(slug,name,kind,intro,is_trending,trending_sort) VALUES('shitkal-2026','শীত ও শৈত্যপ্রবাহ ২০২৬','event','দেশজুড়ে শীত ও শৈত্যপ্রবাহের সব খবর এক জায়গায়।',true,0) RETURNING id`).Scan(&eventID)
	for i, t := range []string{"স্বর্ণের দাম", "বিপিএল ২০২৭", "ডেঙ্গু পরিস্থিতি", "এসএসসি ফল", "নামাজের সময়সূচি", "মেট্রোরেল"} {
		db.Exec(ctx, `INSERT INTO tags(slug,name,kind,is_trending,trending_sort) VALUES($1,$2,'topic',true,$3) ON CONFLICT DO NOTHING`, fmt.Sprintf("topic-%d", i+1), t, i+1)
	}
	body := `<p>রংপুর, দিনাজপুর ও কুড়িগ্রামসহ উত্তরাঞ্চলের ১২ জেলায় গতকাল থেকে মৃদু শৈত্যপ্রবাহ বইছে। ভোর থেকে ঘন কুয়াশায় সড়ক ও নৌপথে যান চলাচল ব্যাহত হচ্ছে।</p><h2>প্রস্তুতি কোথায় দাঁড়িয়ে</h2><p>আবহাওয়া অধিদপ্তরের জ্যেষ্ঠ আবহাওয়াবিদ বলেন, ডিসেম্বরের দ্বিতীয় সপ্তাহে আরও একটি শৈত্যপ্রবাহের আশঙ্কা রয়েছে।</p><blockquote><p>“প্রত্যন্ত চরাঞ্চলের মানুষের কাছে আগে কম্বল পৌঁছাতে চাই।”</p></blockquote><p>জেলা প্রশাসন জানিয়েছে, প্রথম ধাপে ৪০ হাজার কম্বল বিতরণ করা হবে।</p>`
	r := rand.New(rand.NewSource(7))
	now := time.Now()
	k := 0
	var kurigram, netrokona int
	db.QueryRow(ctx, `SELECT id FROM districts WHERE name='Kurigram'`).Scan(&kurigram)
	db.QueryRow(ctx, `SELECT id FROM districts WHERE name='Netrokona'`).Scan(&netrokona)
	for slug, heads := range demoHeadlines {
		var sid int
		db.QueryRow(ctx, `SELECT id FROM sections WHERE slug=$1`, slug).Scan(&sid)
		for _, h := range heads {
			k++
			typ := "news"
			if slug == "opinion" {
				typ = "opinion"
			}
			pub := now.Add(-time.Duration(k*17+r.Intn(15)) * time.Minute)
			var id int64
			err := db.QueryRow(ctx, `INSERT INTO articles(slug,type,status,headline,summary,body,body_html,body_text,byline,primary_section_id,featured_media_id,author_id,
				published_at,first_published_at,reading_minutes,report_type,view_count,search_tsv)
				VALUES($1,$2,'published',$3,$4,'{"type":"doc","content":[]}',$5,$6,'নিজস্ব প্রতিবেদক, ঢাকা',$7,$8,$9,$10,$10,4,'মাঠপর্যায়ের প্রতিবেদন',$11,
				to_tsvector('simple',$3)) RETURNING id`,
				fmt.Sprintf("demo-%d", k), typ, h, "আবহাওয়া অধিদপ্তর বলছে, আগামী তিন দিনে তাপমাত্রা আরও দুই থেকে তিন ডিগ্রি কমতে পারে।", body, h, sid, mediaIDs[k%len(mediaIDs)], adminID, pub, r.Intn(5000)).Scan(&id)
			if err != nil {
				return err
			}
			if k%5 == 0 || slug == "national" && k < 3 {
				db.Exec(ctx, `INSERT INTO article_tags VALUES($1,$2)`, id, eventID)
			}
			if slug == "country" {
				d := netrokona
				if k%2 == 0 {
					d = kurigram
				}
				db.Exec(ctx, `INSERT INTO article_locations(article_id,district_id,division_id) VALUES($1,$2,(SELECT division_id FROM districts WHERE id=$2))`, id, d)
			}
		}
	}
	// A few photo stories and videos for the galleries.
	for i, h := range []string{"কুয়াশার চাদরে মোড়া ভোরের ঢাকা", "সরিষা ফুলে হলুদ মাঠ", "হাওরে পাখির মেলা", "শীতের পিঠার উৎসব", "নদীর বুকে ভাসমান হাট"} {
		db.Exec(ctx, `INSERT INTO articles(slug,type,status,headline,primary_section_id,featured_media_id,author_id,published_at,first_published_at,body_html)
			VALUES($1,'photo','published',$2,(SELECT id FROM sections WHERE slug='photo'),$3,$4,$5,$5,'<p>ফটো স্টোরি</p>')`, fmt.Sprintf("photo-%d", i), h, mediaIDs[i%len(mediaIDs)], adminID, now.Add(-time.Duration(i+1)*time.Hour))
	}
	for i, h := range []string{"হাওরের জীবন: শীতের শুরুতে যেভাবে বদলে যায় কৃষকের দিন", "শীতে ঢাকার ফুটপাতে গরম কাপড়ের বাজার", "এক নজরে আজকের খেলার খবর", "কৃষকের মুখে আমন কাটার গল্প", "ঢাকার নতুন ফ্লাইওভার: কতটা সুবিধা মিলবে"} {
		db.Exec(ctx, `INSERT INTO articles(slug,type,status,headline,primary_section_id,featured_media_id,author_id,published_at,first_published_at,video_url,body_html)
			VALUES($1,'video','published',$2,(SELECT id FROM sections WHERE slug='video'),$3,$4,$5,$5,'https://www.youtube.com/watch?v=aqz-KE-bpKQ','<p>ভিডিও</p>')`, fmt.Sprintf("video-%d", i), h, mediaIDs[(i+2)%len(mediaIDs)], adminID, now.Add(-time.Duration(i+2)*time.Hour))
	}
	var pid int64
	db.QueryRow(ctx, `INSERT INTO polls(question,is_active,show_on_home) VALUES('মেট্রোরেলের সময় রাত ১১টা পর্যন্ত বাড়ানোর সিদ্ধান্ত কি যথেষ্ট?',true,true) RETURNING id`).Scan(&pid)
	for i, o := range []string{"হ্যাঁ", "না", "মন্তব্য নেই"} {
		db.Exec(ctx, `INSERT INTO poll_options(poll_id,label,votes,sort) VALUES($1,$2,$3,$4)`, pid, o, []int{2860, 1010, 340}[i], i)
	}
	db.Exec(ctx, `UPDATE homepage_blocks SET config = jsonb_build_object('event_tag_id',$1::int,'poll_id',$2::int) WHERE type='trio'`, eventID, pid)
	db.Exec(ctx, `INSERT INTO breaking_news(text,show_ticker,created_by) VALUES
		('রাজধানীর মেট্রোরেল চলাচল আজ রাত ১১টা পর্যন্ত বাড়ানো হলো',true,$1),
		('উত্তরাঞ্চলে মৃদু শৈত্যপ্রবাহ, তাপমাত্রা নামল ৯ ডিগ্রিতে',true,$1),
		('বিপিএলের সূচি ঘোষণা আগামীকাল',true,$1)`, adminID)
	widgets := map[string]string{
		"gold":        `{"unit":"প্রতি ভরি","rows":[{"label":"২২ ক্যারেট","value":"১,৫৮,৮০৫"},{"label":"২১ ক্যারেট","value":"১,৫১,৬০৮"},{"label":"১৮ ক্যারেট","value":"১,২৯,৯৮৪"},{"label":"সনাতন","value":"১,০৭,৮২৮"},{"label":"রুপা (২২ ক্যা.)","value":"২,৭৮৩"}]}`,
		"scores":      `{"title":"ক্রিকেট","rows":[{"label":"বাংলাদেশ","value":"২৪৫/৬ (৪৬.২)","live":true},{"label":"জিম্বাবুয়ে","value":"২৪৪/৯ (৫০)"},{"label":"চাই আর ২২ রান","value":"২০ বল"}],"note":"লাইভ · তৃতীয় ওয়ানডে, মিরপুর"}`,
		"weather":     `{"rows":[{"label":"ঢাকা","value":"২১° · কুয়াশা"},{"label":"চট্টগ্রাম","value":"২৩° · রোদ"},{"label":"রাজশাহী","value":"১৫° · শীত"},{"label":"সিলেট","value":"১৯° · মেঘলা"},{"label":"রংপুর","value":"১৩° · শীত"}]}`,
		"currency":    `{"unit":"টাকায়","rows":[{"label":"মার্কিন ডলার","value":"১২২.০০"},{"label":"ইউরো","value":"১৪১.৮০"},{"label":"পাউন্ড","value":"১৬২.৪৫"},{"label":"সৌদি রিয়াল","value":"৩২.৫০"},{"label":"ভারতীয় রুপি","value":"১.৪০"}]}`,
		"daily_brief": `{"title":"৫ মিনিটে আজকের গুরুত্বপূর্ণ সব খবর","edition":"সন্ধ্যা সংস্করণ","approved":true,"items":["উত্তরাঞ্চলে শৈত্যপ্রবাহের শঙ্কা, ১২ জেলায় শীতবস্ত্র বিতরণ","নভেম্বরে রেমিট্যান্স ২৯৮ কোটি ডলার, এক মাসে সর্বোচ্চ","বিশ্বকাপ বাছাইয়ে শেষ মুহূর্তের গোলে বাংলাদেশের জয়","মেট্রোরেল চলবে রাত ১১টা পর্যন্ত"],"note":"এআই সহায়তায় তৈরি, সম্পাদক যাচাইকৃত"}`,
	}
	for k, v := range widgets {
		db.Exec(ctx, `INSERT INTO widget_data(key,data,source) VALUES($1,$2,'demo') ON CONFLICT DO NOTHING`, k, v)
	}
	slog.Info("seeded demo content", "articles", k+10)
	return nil
}

// toneWAV makes a short, quiet two-note tone so demo podcasts have something to play.
func toneWAV(seconds int) []byte {
	const rate = 8000
	n := rate * seconds
	var b bytes.Buffer
	le := func(v uint32, size int) {
		for i := 0; i < size; i++ {
			b.WriteByte(byte(v >> (8 * i)))
		}
	}
	b.WriteString("RIFF")
	le(uint32(36+n), 4)
	b.WriteString("WAVEfmt ")
	le(16, 4)
	le(1, 2)
	le(1, 2)
	le(rate, 4)
	le(rate, 4)
	le(1, 2)
	le(8, 2)
	b.WriteString("data")
	le(uint32(n), 4)
	for i := 0; i < n; i++ {
		f := 440.0
		if (i/(rate/2))%2 == 1 {
			f = 554.37
		}
		b.WriteByte(byte(128 + 40*math.Sin(2*math.Pi*f*float64(i)/rate)))
	}
	return b.Bytes()
}

// SeedDemoExtras adds sample podcasts, shorts and Dhaka-tagged stories to an
// existing demo database. It runs once, and only when demo stories are present.
func SeedDemoExtras(ctx context.Context, db *pgxpool.Pool, upload Uploader) error {
	var demo, done int
	db.QueryRow(ctx, `SELECT (SELECT count(*) FROM articles WHERE slug LIKE 'demo-%'), (SELECT count(*) FROM articles WHERE slug='podcast-0')`).Scan(&demo, &done)
	if demo == 0 || done > 0 {
		return nil
	}
	var adminID int64
	db.QueryRow(ctx, `SELECT id FROM staff_users ORDER BY id LIMIT 1`).Scan(&adminID)
	mediaIDs := []int64{}
	rows, _ := db.Query(ctx, `SELECT id FROM media WHERE kind='image' ORDER BY id LIMIT 6`)
	for rows.Next() {
		var id int64
		rows.Scan(&id)
		mediaIDs = append(mediaIDs, id)
	}
	rows.Close()
	if len(mediaIDs) == 0 {
		return nil
	}
	key, err := upload(ctx, toneWAV(6), "demo.wav")
	if err != nil {
		return fmt.Errorf("demo audio: %w", err)
	}
	var audioID int64
	db.QueryRow(ctx, `INSERT INTO media(object_key,kind,mime,size_bytes,title,uploaded_by) VALUES($1,'audio','audio/wave',0,'ডেমো অডিও',$2) RETURNING id`, key, adminID).Scan(&audioID)
	now := time.Now()
	for i, h := range []string{"আজকের সকাল: পাঁচ মিনিটে দিনের খবর", "অর্থনীতির হালচাল: রেমিট্যান্স কেন বাড়ছে", "মাঠের গল্প: বাছাইপর্বের জয় কীভাবে এল"} {
		db.Exec(ctx, `INSERT INTO articles(slug,type,status,headline,summary,primary_section_id,featured_media_id,audio_media_id,author_id,published_at,first_published_at,body_html,body_text)
			VALUES($1,'podcast','published',$2,'আজকের আলোকিত সকালের পডকাস্ট। এটি একটি নমুনা পর্ব।',(SELECT id FROM sections WHERE slug='podcast'),$3,$4,$5,$6,$6,'<p>এটি একটি নমুনা পডকাস্ট পর্ব। CMS থেকে নিজের অডিও ফাইল (MP3) যুক্ত করুন।</p>','নমুনা পডকাস্ট পর্ব')`,
			fmt.Sprintf("podcast-%d", i), h, mediaIDs[(i+1)%len(mediaIDs)], audioID, adminID, now.Add(-time.Duration(i*3+1)*time.Hour))
	}
	for i, h := range []string{"৬০ সেকেন্ডে আজকের শীর্ষ খবর", "কুয়াশায় ঢাকা সকাল", "বিপিএল নিলাম এক মিনিটে", "শীতের পিঠা বানানোর সহজ উপায়"} {
		db.Exec(ctx, `INSERT INTO articles(slug,type,status,headline,primary_section_id,featured_media_id,author_id,published_at,first_published_at,video_url,transparency,body_html)
			VALUES($1,'video','published',$2,(SELECT id FROM sections WHERE slug='video'),$3,$4,$5,$5,'https://www.youtube.com/watch?v=aqz-KE-bpKQ','{"is_short":true}','<p>শর্টস</p>')`,
			fmt.Sprintf("short-%d", i), h, mediaIDs[(i+3)%len(mediaIDs)], adminID, now.Add(-time.Duration(i+1)*90*time.Minute))
	}
	// Give Dhaka some local stories so "আমার জেলা" shows news for the default district.
	db.Exec(ctx, `INSERT INTO article_locations(article_id,district_id,division_id)
		SELECT a.id, d.id, d.division_id FROM articles a, districts d
		WHERE d.name='Dhaka' AND a.slug LIKE 'demo-%' AND a.primary_section_id=(SELECT id FROM sections WHERE slug='national')
		AND NOT EXISTS (SELECT 1 FROM article_locations l WHERE l.article_id=a.id)`)
	slog.Info("seeded demo extras")
	return nil
}
