package site

import (
	"encoding/xml"
	"fmt"
	"net/http"
	"slices"
	"strings"
)

func xmlDoc(v any) ([]byte, error) {
	b, err := xml.Marshal(v)
	return append([]byte(xml.Header), b...), err
}

func rss(c Config, posts []*Post) ([]byte, error) {
	// Feed readers use the guid to tell old posts from new ones: it must never change.
	type guid struct {
		Permalink bool   `xml:"isPermaLink,attr"`
		URL       string `xml:",chardata"`
	}
	type item struct {
		Title       string `xml:"title"`
		Link        string `xml:"link"`
		GUID        guid   `xml:"guid"`
		Description string `xml:"description"`
		PubDate     string `xml:"pubDate"`
	}
	var items []item
	for _, p := range posts {
		url := origin + p.URL()
		items = append(items, item{p.Title, url, guid{true, url}, p.Description, p.Date.Format(http.TimeFormat)})
	}
	return xmlDoc(struct {
		XMLName     xml.Name `xml:"rss"`
		Version     string   `xml:"version,attr"`
		Title       string   `xml:"channel>title"`
		Description string   `xml:"channel>description"`
		Link        string   `xml:"channel>link"`
		Items       []item   `xml:"channel>item"`
	}{Version: "2.0", Title: c.Name, Description: c.Description, Link: origin + "/", Items: items})
}

const sitemapNS = "http://www.sitemaps.org/schemas/sitemap/0.9"

type loc struct {
	Loc string `xml:"loc"`
}

func sitemap(paths []string) ([]byte, error) {
	var urls []loc
	for _, p := range slices.Sorted(slices.Values(paths)) {
		urls = append(urls, loc{origin + p})
	}
	return xmlDoc(struct {
		XMLName xml.Name `xml:"urlset"`
		NS      string   `xml:"xmlns,attr"`
		URLs    []loc    `xml:"url"`
	}{NS: sitemapNS, URLs: urls})
}

func sitemapIndex() ([]byte, error) {
	return xmlDoc(struct {
		XMLName xml.Name `xml:"sitemapindex"`
		NS      string   `xml:"xmlns,attr"`
		Maps    []loc    `xml:"sitemap"`
	}{NS: sitemapNS, Maps: []loc{{origin + "/sitemap-0.xml"}}})
}

func robots() []byte {
	rules := func(bots []string, rule string) string {
		var s []string
		for _, b := range bots {
			s = append(s, "User-agent: "+b+"\n"+rule+": /")
		}
		return strings.Join(s, "\n\n")
	}
	return fmt.Appendf(nil, `# Global rules
User-agent: *
Allow: /
Content-Signal: search=yes, ai-input=yes, ai-train=yes

# AI bots - Allowed
%s

# AI bots - Blocked
%s

Sitemap: %s/sitemap-index.xml
`, rules(allowedBots, "Allow"), rules(blockedBots, "Disallow"), origin)
}
