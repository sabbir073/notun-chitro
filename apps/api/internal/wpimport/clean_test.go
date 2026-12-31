package wpimport

import "testing"

func TestClean(t *testing.T) {
	img := func(src string) string {
		if src == "https://old.com/wp-content/a.jpg" {
			return "/img/a"
		}
		return ""
	}
	for in, want := range map[string]string{
		`<p style="text-align:justify"><strong>নাম:</strong> লেখা।</p><p>&nbsp;</p><p></p>`:  `<p><strong>নাম:</strong> লেখা।</p>`,
		`<div class="gs"><div dir="auto">এক</div><div dir="auto"></div><div>দুই</div></div>`: `<p>এক</p><p>দুই</p>`,
		`<p>আগে <img src="https://old.com/wp-content/a.jpg" alt="ছ"> পরে</p>`:                `<p>আগে</p><img src="/img/a" alt="ছ"><p>পরে</p>`,
		`<p>ক<img src="https://fbcdn.net/x.jpg"></p>`:                                        `<p>ক</p>`,
		`<strong>ক<p>খ</p></strong>`:                                                         `<p><strong>ক</strong></p><p><strong>খ</strong></p>`,
		`<ul><li>এক</li><li> </li><li><b>দুই</b></li></ul>`:                                  `<ul><li><p>এক</p></li><li><p><strong>দুই</strong></p></li></ul>`,
		`<h1>শিরোনাম</h1><script>alert(1)</script>র‌্যাব<br><br>`:                            `<h2>শিরোনাম</h2><p>র‌্যাব</p>`,
		`<a href="https://www.old.com/x/">ক</a> <a href="javascript:x">খ</a> 1 < 2`:          `<p><a href="/x/">ক</a> খ 1 &lt; 2</p>`,
		`<iframe src="https://www.youtube.com/embed/aqz-KE-bpKQ?a=1"></iframe>`:              `<div data-youtube-video=""><iframe src="https://www.youtube-nocookie.com/embed/aqz-KE-bpKQ" width="640" height="360" allowfullscreen="true"></iframe></div>`,
	} {
		got, err := Clean(in, "https://old.com", img)
		if err != nil || got != want {
			t.Errorf("Clean(%s)\n got %s\nwant %s (%v)", in, got, want, err)
		}
	}
}
