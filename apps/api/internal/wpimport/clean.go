package wpimport

import (
	"html"
	"net/url"
	"regexp"
	"strings"

	"golang.org/x/net/html/atom"

	xhtml "golang.org/x/net/html"
)

// imageFunc copies a picture into the new media library and returns the HTML
// address and alt text to use for it, or "" when the picture should be left out.
type imageFunc func(src string) string

var youtubeRe = regexp.MustCompile(`(?:youtube(?:-nocookie)?\.com/(?:embed/|watch\?(?:.*&)?v=|shorts/)|youtu\.be/)([\w-]{11})`)

// Characters pasted from mail and Word that show as nothing. ZWNJ and ZWJ stay: Bangla spelling needs them.
var invisible = strings.NewReplacer("\u200b", "", "\ufeff", "", "\u2060", "", "\u00ad", "", "\u00a0", " ")

var inlineTags = map[atom.Atom]string{atom.Strong: "strong", atom.B: "strong", atom.Em: "em", atom.I: "em", atom.U: "u", atom.Ins: "u", atom.S: "s", atom.Del: "s", atom.Sub: "sub", atom.Sup: "sup"}
var skipTags = map[atom.Atom]bool{atom.Script: true, atom.Style: true, atom.Noscript: true, atom.Form: true, atom.Button: true, atom.Input: true, atom.Svg: true, atom.Object: true, atom.Embed: true, atom.Head: true}

type cleaner struct {
	out   strings.Builder // finished blocks
	para  strings.Builder // paragraph being collected
	open  []string        // inline tags open in the paragraph
	block string          // tag of the current text block
	site  string
	image imageFunc
	video string
}

// Clean rewrites a WordPress body as the simple HTML the CMS editor produces:
// paragraphs, headings, lists, quotes, links, pictures and YouTube videos.
func Clean(body, site string, image imageFunc) (string, error) {
	doc, err := xhtml.Parse(strings.NewReader(body))
	if err != nil {
		return "", err
	}
	c := &cleaner{block: "p", site: site, image: image}
	c.walk(doc)
	c.flush()
	return c.out.String(), nil
}

var emptyInline = regexp.MustCompile(`<(strong|em|u|s|sub|sup)>(\s|<br>)*</(strong|em|u|s|sub|sup)>`)
var edgeBreaks = regexp.MustCompile(`^(\s|<br>)+|(\s|<br>)+$`)
var spaces = regexp.MustCompile(`[ \t\r\n]+`)
var anyTag = regexp.MustCompile(`<[^>]*>`)

func (c *cleaner) flush() {
	for i := len(c.open) - 1; i >= 0; i-- {
		c.para.WriteString("</" + tagName(c.open[i]) + ">")
	}
	s := spaces.ReplaceAllString(c.para.String(), " ")
	c.para.Reset()
	for i := 0; i < 4; i++ {
		s = emptyInline.ReplaceAllString(s, "")
	}
	s = edgeBreaks.ReplaceAllString(s, "")
	if strings.TrimSpace(anyTag.ReplaceAllString(s, "")) != "" {
		c.out.WriteString("<" + c.block + ">" + s + "</" + c.block + ">")
	}
	for _, t := range c.open {
		c.para.WriteString("<" + t + ">")
	}
}

func tagName(open string) string { return strings.SplitN(open, " ", 2)[0] }

func attr(n *xhtml.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return strings.TrimSpace(a.Val)
		}
	}
	return ""
}

func (c *cleaner) children(n *xhtml.Node) {
	for k := n.FirstChild; k != nil; k = k.NextSibling {
		c.walk(k)
	}
}

func (c *cleaner) inline(open string, n *xhtml.Node) {
	c.para.WriteString("<" + open + ">")
	c.open = append(c.open, open)
	c.children(n)
	c.open = c.open[:len(c.open)-1]
	c.para.WriteString("</" + tagName(open) + ">")
}

// textBlock collects n's text in blocks of the given tag.
func (c *cleaner) textBlock(tag string, n *xhtml.Node) {
	c.flush()
	prev := c.block
	c.block = tag
	c.children(n)
	c.flush()
	c.block = prev
}

func (c *cleaner) wrap(tag string, n *xhtml.Node) {
	c.flush()
	start := c.out.Len()
	c.out.WriteString("<" + tag + ">")
	inner := c.out.Len()
	c.textBlock("p", n)
	if c.out.Len() == inner { // nothing inside
		s := c.out.String()[:start]
		c.out.Reset()
		c.out.WriteString(s)
		return
	}
	c.out.WriteString("</" + tag + ">")
}

func (c *cleaner) walk(n *xhtml.Node) {
	if n.Type == xhtml.TextNode {
		c.para.WriteString(html.EscapeString(invisible.Replace(n.Data)))
		return
	}
	if n.Type == xhtml.CommentNode || skipTags[n.DataAtom] {
		return
	}
	if t, ok := inlineTags[n.DataAtom]; ok {
		c.inline(t, n)
		return
	}
	switch n.DataAtom {
	case atom.Br:
		c.para.WriteString("<br>")
	case atom.A:
		if href := c.link(attr(n, "href")); href != "" {
			c.inline(`a href="`+html.EscapeString(href)+`"`, n)
		} else {
			c.children(n)
		}
	case atom.H1, atom.H2:
		c.textBlock("h2", n)
	case atom.H3, atom.H4, atom.H5, atom.H6:
		c.textBlock("h3", n)
	case atom.Ul, atom.Ol:
		c.wrap(n.Data, n)
	case atom.Li:
		if c.out.Len() > 0 {
			c.wrap("li", n)
		}
	case atom.Blockquote:
		c.wrap("blockquote", n)
	case atom.Img:
		src := attr(n, "src")
		if lazy := attr(n, "data-src"); lazy != "" {
			src = lazy
		}
		if u := c.image(src); u != "" {
			c.flush()
			c.out.WriteString(`<img src="` + html.EscapeString(u) + `" alt="` + html.EscapeString(attr(n, "alt")) + `">`)
		}
	case atom.Iframe:
		if m := youtubeRe.FindStringSubmatch(attr(n, "src")); m != nil {
			c.flush()
			c.video = m[1]
			c.out.WriteString(`<div data-youtube-video=""><iframe src="https://www.youtube-nocookie.com/embed/` + m[1] + `" width="640" height="360" allowfullscreen="true"></iframe></div>`)
		}
	case atom.Td, atom.Th:
		c.children(n)
		c.para.WriteString(" ")
	case atom.P, atom.Div, atom.Section, atom.Article, atom.Figure, atom.Figcaption, atom.Tr, atom.Table, atom.Pre, atom.Hr, atom.Dt, atom.Dd, atom.Aside, atom.Center:
		c.flush()
		c.children(n)
		c.flush()
	default:
		c.children(n)
	}
}

// link keeps web and mail links; links to the old site become relative, so they follow its redirects.
func (c *cleaner) link(href string) string {
	u, err := url.Parse(href)
	if err != nil {
		return ""
	}
	switch u.Scheme {
	case "http", "https":
		if sameHost(u, c.site) {
			if strings.HasPrefix(u.Path, "/wp-content/") {
				return "" // a photo's own page; the photo itself is imported
			}
			u.Scheme, u.Host = "", ""
			if u.Path == "" {
				u.Path = "/"
			}
		}
		return u.String()
	case "mailto", "tel":
		return u.String()
	}
	return ""
}

func sameHost(u *url.URL, site string) bool {
	s, err := url.Parse(site)
	return err == nil && strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.") == strings.TrimPrefix(strings.ToLower(s.Hostname()), "www.")
}
