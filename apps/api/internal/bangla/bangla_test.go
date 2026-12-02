package bangla

import "testing"

func TestSlugify(t *testing.T) {
	for _, c := range []string{"উত্তরাঞ্চলে শৈত্যপ্রবাহের শঙ্কা, ১২ জেলায়", "Padma Bridge রেল", "ঢাকা"} {
		t.Log(Slugify(c))
	}
	if Digits("2026") != "২০২৬" {
		t.Fatal("digits")
	}
}
