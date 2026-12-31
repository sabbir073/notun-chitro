// Package bangla has small helpers for Bangla text on the server side.
package bangla

import (
	"regexp"
	"strings"
	"unicode"
)

var digits = []rune("০১২৩৪৫৬৭৮৯")

func Digits(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r >= '0' && r <= '9' {
			b.WriteRune(digits[r-'0'])
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// Simple phonetic romanisation used for URL slugs when the editor does not
// give an English slug. It is intentionally lossy.
var translit = map[rune]string{
	'অ': "o", 'আ': "a", 'ই': "i", 'ঈ': "i", 'উ': "u", 'ঊ': "u", 'ঋ': "ri", 'এ': "e", 'ঐ': "oi", 'ও': "o", 'ঔ': "ou",
	'ক': "k", 'খ': "kh", 'গ': "g", 'ঘ': "gh", 'ঙ': "ng", 'চ': "ch", 'ছ': "chh", 'জ': "j", 'ঝ': "jh", 'ঞ': "n",
	'ট': "t", 'ঠ': "th", 'ড': "d", 'ঢ': "dh", 'ণ': "n", 'ত': "t", 'থ': "th", 'দ': "d", 'ধ': "dh", 'ন': "n",
	'প': "p", 'ফ': "f", 'ব': "b", 'ভ': "bh", 'ম': "m", 'য': "j", 'র': "r", 'ল': "l", 'শ': "sh", 'ষ': "sh",
	'স': "s", 'হ': "h", '\u09DC': "r", '\u09DD': "rh", '\u09DF': "y", 'ৎ': "t", 'ং': "ng", 'ঃ': "h", 'ঁ': "",
	'া': "a", 'ি': "i", 'ী': "i", 'ু': "u", 'ূ': "u", 'ৃ': "ri", 'ে': "e", 'ৈ': "oi", 'ো': "o", 'ৌ': "ou", '্': "",
	'০': "0", '১': "1", '২': "2", '৩': "3", '৪': "4", '৫': "5", '৬': "6", '৭': "7", '৮': "8", '৯': "9",
}

// JoinNukta writes ড়, ঢ় and য় as one character each; both spellings are in use in old addresses.
func JoinNukta(s string) string { return nukta.Replace(s) }

var nukta = strings.NewReplacer("ড\u09BC", "\u09DC", "ঢ\u09BC", "\u09DD", "য\u09BC", "\u09DF")

var consonants = "কখগঘঙচছজঝঞটঠডঢণতথদধনপফবভমযরলশষসহ\u09DC\u09DD\u09DF"
var signs = "ািীুূৃেৈোৌ্ং"
var nonSlug = regexp.MustCompile(`[^a-z0-9]+`)

func Slugify(s string) string {
	s = JoinNukta(s)
	rs := []rune(strings.ToLower(strings.TrimSpace(s)))
	var b strings.Builder
	for i, r := range rs {
		if t, ok := translit[r]; ok {
			b.WriteString(t)
			// inherent vowel "o" after a consonant not followed by a sign
			if strings.ContainsRune(consonants, r) && i+1 < len(rs) && strings.ContainsRune(consonants, rs[i+1]) && !strings.ContainsRune(signs, rs[i+1]) {
				b.WriteString("o")
			}
			continue
		}
		if r < unicode.MaxASCII {
			b.WriteRune(r)
		} else {
			b.WriteRune('-')
		}
	}
	out := strings.Trim(nonSlug.ReplaceAllString(b.String(), "-"), "-")
	if len(out) > 80 {
		out = strings.Trim(out[:80], "-")
	}
	if out == "" {
		out = "news"
	}
	return out
}
