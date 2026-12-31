package db

import (
	"context"
	_ "embed"
	"encoding/json"
	"log/slog"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/sabbir073/notun-chitro/apps/api/internal/auth"
	"github.com/sabbir073/notun-chitro/apps/api/internal/bangla"
)

//go:embed locations.json
var locationsJSON []byte

// SeedEssentials inserts roles, the first admin, locations, sections, menus,
// homepage blocks and static pages if they do not exist yet. Safe to re-run.
func SeedEssentials(ctx context.Context, db *pgxpool.Pool, adminEmail, adminPassword string) error {
	for _, r := range auth.DefaultRoles() {
		_, err := db.Exec(ctx, `INSERT INTO roles(key,name,permissions,require_2fa,is_system) VALUES($1,$2,$3,$4,true)
			ON CONFLICT (key) DO UPDATE SET permissions = CASE WHEN roles.key='super_admin' THEN EXCLUDED.permissions ELSE roles.permissions END`, r.Key, r.Name, r.Perms, r.Require2FA)
		if err != nil {
			return err
		}
	}
	var n int
	db.QueryRow(ctx, `SELECT count(*) FROM staff_users`).Scan(&n)
	if n == 0 {
		_, err := db.Exec(ctx, `INSERT INTO staff_users(email,name,password_hash,role_id) VALUES($1,'সুপার অ্যাডমিন',$2,(SELECT id FROM roles WHERE key='super_admin'))`,
			strings.ToLower(adminEmail), auth.HashPassword(adminPassword))
		if err != nil {
			return err
		}
		slog.Info("created first super admin", "email", adminEmail)
	}

	db.QueryRow(ctx, `SELECT count(*) FROM divisions`).Scan(&n)
	if n == 0 {
		var raw struct {
			Divisions []map[string]any `json:"divisions"`
			Districts []map[string]any `json:"districts"`
			Upazilas  []map[string]any `json:"upazilas"`
		}
		if err := json.Unmarshal(locationsJSON, &raw); err != nil {
			return err
		}
		tx, _ := db.Begin(ctx)
		for _, d := range raw.Divisions {
			name := d["name"].(string)
			tx.Exec(ctx, `INSERT INTO divisions(id,name,name_bn,slug) VALUES($1,$2,$3,$4)`, int(d["id"].(float64)), name, d["bn"], bangla.Slugify(name))
		}
		for _, d := range raw.Districts {
			name := d["name"].(string)
			tx.Exec(ctx, `INSERT INTO districts(id,division_id,name,name_bn,slug) VALUES($1,$2,$3,$4,$5)`, int(d["id"].(float64)), int(d["division_id"].(float64)), name, d["bn"], bangla.Slugify(name))
		}
		for _, u := range raw.Upazilas {
			name := u["name"].(string)
			tx.Exec(ctx, `INSERT INTO upazilas(id,district_id,name,name_bn,slug) VALUES($1,$2,$3,$4,$5)`, int(u["id"].(float64)), int(u["district_id"].(float64)), name, u["bn"], bangla.Slugify(name))
		}
		if err := tx.Commit(ctx); err != nil {
			return err
		}
		slog.Info("seeded locations", "divisions", len(raw.Divisions), "districts", len(raw.Districts), "upazilas", len(raw.Upazilas))
	}

	db.QueryRow(ctx, `SELECT count(*) FROM sections`).Scan(&n)
	if n == 0 {
		secs := [][2]string{
			{"national", "জাতীয়"}, {"politics", "রাজনীতি"}, {"economy", "অর্থনীতি"}, {"country", "সারাদেশ"}, {"international", "আন্তর্জাতিক"},
			{"sports", "খেলা"}, {"entertainment", "বিনোদন"}, {"opinion", "মতামত"}, {"video", "ভিডিও"},
			{"law-courts", "আইন-আদালত"}, {"crime", "অপরাধ"}, {"probash", "প্রবাস"}, {"education", "শিক্ষা"}, {"health", "স্বাস্থ্য"},
			{"lifestyle", "লাইফস্টাইল"}, {"technology", "প্রযুক্তি"}, {"religion", "ধর্ম"}, {"jobs", "চাকরি"}, {"literature", "সাহিত্য"},
			{"agriculture", "কৃষি"}, {"women", "নারী"}, {"feature", "ফিচার"}, {"photo", "ফটো গ্যালারি"}, {"kids", "শিশু-কিশোর"}, {"gonomadhyam", "গণমাধ্যম"},
			{"podcast", "পডকাস্ট"},
		}
		for i, s := range secs {
			db.Exec(ctx, `INSERT INTO sections(slug,name,sort,description) VALUES($1,$2,$3,$4)`, s[0], s[1], i+1, s[1]+" বিভাগের সর্বশেষ খবর")
		}
		sec := func(slug string) int {
			var id int
			db.QueryRow(ctx, `SELECT id FROM sections WHERE slug=$1`, slug).Scan(&id)
			return id
		}
		// Main navigation
		db.Exec(ctx, `INSERT INTO menus(key,name) VALUES
			('main','প্রধান মেনু'),('more','"আরও" মেগা মেনু'),('top','উপরের ইউটিলিটি লিংক'),
			('footer_sections','ফুটার: বিভাগ'),('footer_more','ফুটার: আরও'),('footer_services','ফুটার: সেবা'),('footer_bottom','ফুটার: নিচের লিংক'),('mobile_tabs','মোবাইল ট্যাব বার')`)
		menu := func(key string) int {
			var id int
			db.QueryRow(ctx, `SELECT id FROM menus WHERE key=$1`, key).Scan(&id)
			return id
		}
		item := func(menuKey string, parent *int, sort int, label, url, sectionSlug, icon string, highlight bool) int {
			var sid *int
			if sectionSlug != "" {
				x := sec(sectionSlug)
				sid = &x
			}
			var id int
			db.QueryRow(ctx, `INSERT INTO menu_items(menu_id,parent_id,label,url,section_id,icon,highlight,sort) VALUES($1,$2,$3,$4,$5,$6,$7,$8) RETURNING id`,
				menu(menuKey), parent, label, url, sid, icon, highlight, sort).Scan(&id)
			return id
		}
		item("main", nil, 0, "সর্বশেষ", "/latest", "", "", false)
		for i, s := range []string{"national", "politics", "economy", "country", "international", "sports", "entertainment", "opinion"} {
			item("main", nil, i+1, "", "", s, "", false)
		}
		item("main", nil, 9, "ভিডিও", "/video", "", "", false)
		groups := []struct {
			title string
			items []string
		}{
			{"সমাজ ও আইন", []string{"law-courts", "crime", "probash", "women"}},
			{"জীবনযাপন", []string{"education", "health", "lifestyle", "religion"}},
			{"জ্ঞান ও কর্ম", []string{"technology", "jobs", "literature", "agriculture"}},
			{"বিশেষ আয়োজন", []string{"feature", "photo", "kids", "gonomadhyam"}},
		}
		for gi, g := range groups {
			pid := item("more", nil, gi, g.title, "", "", "", false)
			for ii, s := range g.items {
				item("more", &pid, ii, "", "", s, "", false)
			}
		}
		item("top", nil, 0, "লাইভ টিভি", "/live-tv", "", "dot", true)
		item("top", nil, 1, "ভিডিও", "/video", "", "", false)
		item("top", nil, 2, "পডকাস্ট", "/podcast", "", "", false)
		item("top", nil, 3, "আর্কাইভ", "/archive", "", "", false)
		item("top", nil, 4, "ইউনিকোড কনভার্টার", "/converter", "", "", false)
		item("top", nil, 5, "বিজ্ঞাপন", "/page/advertise", "", "", false)
		for i, s := range []string{"national", "politics", "economy", "country", "international", "sports"} {
			item("footer_sections", nil, i, "", "", s, "", false)
		}
		for i, s := range []string{"entertainment", "opinion", "lifestyle", "technology", "education", "jobs"} {
			item("footer_more", nil, i, "", "", s, "", false)
		}
		for i, x := range [][2]string{{"ভিডিও", "/video"}, {"পডকাস্ট", "/podcast"}, {"ফটো গ্যালারি", "/photo"}, {"নামাজের সময়সূচি", "/prayer-times"}, {"ইউনিকোড কনভার্টার", "/converter"}, {"আর্কাইভ", "/archive"}} {
			item("footer_services", nil, i, x[0], x[1], "", "", false)
		}
		for i, x := range [][2]string{{"আমাদের সম্পর্কে", "/page/about"}, {"যোগাযোগ", "/page/contact"}, {"বিজ্ঞাপন দিন", "/page/advertise"}, {"গোপনীয়তা নীতি", "/page/privacy"}, {"শর্তাবলি", "/page/terms"}, {"সংশোধনী নীতি", "/page/corrections"}} {
			item("footer_bottom", nil, i, x[0], x[1], "", "", false)
		}
		for i, x := range [][3]string{{"প্রথম পাতা", "/", "home"}, {"সর্বশেষ", "/latest", "clock"}, {"আমার জেলা", "/my-district", "pin"}, {"ভিডিও", "/video", "play"}, {"মেনু", "#menu", "menu"}} {
			item("mobile_tabs", nil, i, x[0], x[1], "", x[2], false)
		}

		// Homepage blocks, in the approved design order.
		cols := func(layout string, slugs ...string) []map[string]any {
			out := []map[string]any{}
			for _, s := range slugs {
				out = append(out, map[string]any{"section_id": sec(s), "layout": layout, "count": 5})
			}
			return out
		}
		mixed := func(pairs ...[2]string) []map[string]any {
			out := []map[string]any{}
			for _, p := range pairs {
				out = append(out, map[string]any{"section_id": sec(p[0]), "layout": p[1], "count": 5})
			}
			return out
		}
		blocks := []struct {
			typ, title, layout string
			cfg                map[string]any
		}{
			{"lead", "", "lead_6", map[string]any{"count": 6}},
			{"brief", "আজকের ব্রিফ", "", map[string]any{}},
			{"ad", "", "", map[string]any{"slot": "home_leaderboard"}},
			{"district", "আমার জেলা", "", map[string]any{}},
			{"section", "", "big_grid", map[string]any{"section_id": sec("national"), "count": 5}},
			{"section_columns", "", "", map[string]any{"columns": cols("lead_list", "politics", "economy", "international")}},
			{"section_columns", "", "", map[string]any{"columns": mixed([2]string{"law-courts", "lead_bullets"}, [2]string{"crime", "thumb_list"}, [2]string{"probash", "grid_2x2"}, [2]string{"education", "bullets"})}},
			{"widgets", "", "", map[string]any{}},
			{"section_columns", "", "", map[string]any{"columns": cols("lead_thumbs", "sports", "entertainment")}},
			{"section_columns", "", "", map[string]any{"columns": mixed([2]string{"lifestyle", "lead_bullets"}, [2]string{"technology", "thumb_list"}, [2]string{"health", "grid_2x2"}, [2]string{"religion", "bullets"})}},
			{"section_columns", "", "", map[string]any{"columns": mixed([2]string{"literature", "lead_bullets"}, [2]string{"jobs", "bullets"}, [2]string{"agriculture", "thumb_list"}, [2]string{"feature", "lead_bullets"})}},
			{"photo_gallery", "ফটো গ্যালারি", "", map[string]any{"count": 5}},
			{"video", "ভিডিও গ্যালারি", "", map[string]any{"count": 5}},
			{"opinion", "মতামত", "", map[string]any{"section_id": sec("opinion"), "count": 4}},
			{"trio", "", "", map[string]any{}},
		}
		for i, b := range blocks {
			cfg, _ := json.Marshal(b.cfg)
			db.Exec(ctx, `INSERT INTO homepage_blocks(type,title,layout,config,sort) VALUES($1,$2,$3,$4,$5)`, b.typ, b.title, b.layout, cfg, i)
		}
		pages := [][2]string{{"about", "আমাদের সম্পর্কে"}, {"contact", "যোগাযোগ"}, {"advertise", "বিজ্ঞাপন দিন"}, {"privacy", "গোপনীয়তা নীতি"}, {"terms", "শর্তাবলি"}, {"corrections", "সংশোধনী নীতি"}}
		const contact = `<p><strong>সম্পাদকীয় কার্যালয়:</strong> বাড়ি নং-১০, রোড নং-০২, সেক্টর নং-০৬ (৫ম তলা), উত্তরা, ঢাকা-১২৩০</p><p><strong>ফোন:</strong> ০২ ৪৮৯৫১১৭৮<br><strong>মোবাইল:</strong> ০১৭৫৬ ৩২৯ ৪৯৬<br><strong>বার্তা বিভাগ:</strong> ০১৮৮২২২৫৪৬২</p><p><strong>ইমেইল:</strong> <a href="mailto:dailyalokitosokalnews@gmail.com">dailyalokitosokalnews@gmail.com</a></p>`
		body := map[string]string{
			"about":     `<p>আজকের আলোকিত সকাল একটি বাংলা সংবাদপত্র। আমাদের মূলমন্ত্র: সত্য প্রকাশে নির্ভীক।</p><h2>সম্পাদকমণ্ডলী</h2><p>ভারপ্রাপ্ত সম্পাদক: মোখলেছুর রহমান মাসুম<br>প্রকাশক: সুইটি আক্তার খানম<br>উপদেষ্টা: এম নাজমুল হাসান</p>` + contact,
			"contact":   contact,
			"advertise": `<p>বিজ্ঞাপনের জন্য যোগাযোগ করুন:</p>` + contact,
		}
		for _, p := range pages {
			html := body[p[0]]
			if html == "" {
				html = "<p>এই পাতার লেখা CMS → স্থির পাতা থেকে সম্পাদনা করুন।</p>"
			}
			db.Exec(ctx, `INSERT INTO pages(slug,title,body_html) VALUES($1,$2,$3) ON CONFLICT DO NOTHING`, p[0], p[1], html)
		}
		slog.Info("seeded sections, menus, homepage and pages")
	}
	return nil
}
