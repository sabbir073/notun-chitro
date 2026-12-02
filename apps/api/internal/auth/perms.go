package auth

// Permission keys checked by the API. The CMS shows them grouped in the
// Users & Roles screen so an admin can build custom roles.
type Perm struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	Group string `json:"group"`
}

var Permissions = []Perm{
	{"article.create", "খবর লিখুন", "খবর"},
	{"article.edit.own", "নিজের খবর সম্পাদনা", "খবর"},
	{"article.edit.any", "যেকোনো খবর সম্পাদনা", "খবর"},
	{"article.publish", "সরাসরি প্রকাশ", "খবর"},
	{"article.publish.breaking", "ব্রেকিং ও পুশ পাঠানো", "খবর"},
	{"article.delete", "খবর মুছুন / অপ্রকাশ", "খবর"},
	{"live.manage", "লাইভ আপডেট", "খবর"},
	{"media.upload", "ছবি/ফাইল আপলোড", "মিডিয়া"},
	{"media.manage", "মিডিয়া লাইব্রেরি সম্পাদনা", "মিডিয়া"},
	{"homepage.arrange", "প্রথম পাতা সাজানো", "প্রথম পাতা"},
	{"breaking.manage", "ব্রেকিং টিকার", "প্রথম পাতা"},
	{"section.manage", "বিভাগ (ক্যাটাগরি)", "কাঠামো"},
	{"menu.manage", "মেনু ও মেগা মেনু", "কাঠামো"},
	{"tag.manage", "ট্যাগ, বিষয় ও ঘটনাপ্রবাহ", "কাঠামো"},
	{"page.manage", "স্থির পাতা", "কাঠামো"},
	{"comment.moderate", "মন্তব্য মডারেশন", "পাঠক"},
	{"poll.manage", "অনলাইন ভোট", "পাঠক"},
	{"ads.manage", "বিজ্ঞাপন", "ব্যবসা"},
	{"widget.manage", "উইজেট ডেটা", "ব্যবসা"},
	{"analytics.view", "অ্যানালিটিক্স দেখা", "ব্যবসা"},
	{"user.manage", "ব্যবহারকারী ও রোল", "প্রশাসন"},
	{"settings.manage", "সেটিংস ও API কী", "প্রশাসন"},
	{"audit.view", "অডিট লগ", "প্রশাসন"},
}

func AllPermKeys() []string {
	out := make([]string, len(Permissions))
	for i, p := range Permissions {
		out[i] = p.Key
	}
	return out
}

type RoleSeed struct {
	Key, Name  string
	Perms      []string
	Require2FA bool
}

func DefaultRoles() []RoleSeed {
	all := AllPermKeys()
	editorial := []string{"article.create", "article.edit.own", "article.edit.any", "article.publish", "article.publish.breaking", "article.delete", "live.manage", "media.upload", "media.manage", "homepage.arrange", "breaking.manage", "tag.manage", "comment.moderate", "poll.manage", "analytics.view"}
	return []RoleSeed{
		{"super_admin", "সুপার অ্যাডমিন", all, true},
		{"editor", "সম্পাদক", append(append([]string{}, editorial...), "section.manage", "menu.manage", "page.manage", "widget.manage", "user.manage", "audit.view"), true},
		{"news_editor", "বার্তা সম্পাদক", editorial, true},
		{"sub_editor", "সহ-সম্পাদক", []string{"article.create", "article.edit.own", "article.edit.any", "article.publish", "live.manage", "media.upload", "tag.manage", "comment.moderate"}, false},
		{"reporter", "প্রতিবেদক", []string{"article.create", "article.edit.own", "media.upload"}, false},
		{"district_correspondent", "জেলা প্রতিনিধি", []string{"article.create", "article.edit.own", "media.upload"}, false},
		{"photographer", "আলোকচিত্রী", []string{"media.upload", "media.manage"}, false},
		{"video_editor", "ভিডিও সম্পাদক", []string{"article.create", "article.edit.own", "media.upload", "media.manage"}, false},
		{"seo_social", "এসইও ও সোশ্যাল", []string{"article.edit.any", "tag.manage", "analytics.view"}, false},
		{"ad_manager", "বিজ্ঞাপন ব্যবস্থাপক", []string{"ads.manage", "analytics.view", "media.upload"}, false},
	}
}
