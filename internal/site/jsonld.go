package site

import (
	"encoding/json"
	"html/template"
	"strings"
	"time"
)

// schema.org data for search engines.

type object map[string]any

const (
	personID  = origin + "/#person"
	websiteID = origin + "/#website"
)

// jsonLD encodes v for a <script> element. json.Marshal escapes <, so it cannot close the tag.
func jsonLD(v object) (template.JS, error) {
	b, err := json.Marshal(v)
	return template.JS(b), err
}

func homeLD(c Config) object {
	var profiles []string
	for _, s := range c.Socials {
		if strings.HasPrefix(s.Href, "http") {
			profiles = append(profiles, s.Href)
		}
	}
	return object{
		"@context": "https://schema.org",
		"@graph": []object{
			{
				"@type": "WebSite", "@id": websiteID, "url": origin + "/", "name": c.Name,
				"description": c.Description, "inLanguage": []string{"en", "it"}, "publisher": object{"@id": personID},
			},
			{
				"@type": "Person", "@id": personID, "name": c.Name, "url": origin + "/",
				"description": c.Description, "sameAs": profiles,
			},
		},
	}
}

func postLD(c Config, p *Post) object {
	url := origin + p.URL()
	ld := object{
		"@context": "https://schema.org", "@type": []string{"BlogPosting", "TechArticle"}, "@id": url + "#article",
		"headline": p.Title, "description": p.Description, "url": url, "mainEntityOfPage": url,
		"datePublished": p.Date.Format(time.RFC3339), "inLanguage": p.Lang, "image": imageURL(p),
		"author":    object{"@type": "Person", "@id": personID, "name": c.Name, "url": origin + "/"},
		"publisher": object{"@id": personID},
		"isPartOf":  object{"@id": websiteID},
	}
	// An edit on the day of publication, or before it, is not an update.
	if len(p.Modified) >= 10 && p.Modified[:10] > p.Date.Format(time.DateOnly) {
		ld["dateModified"] = p.Modified
	}
	return ld
}

func imageURL(p *Post) string { return origin + "/og/" + p.ID + ".png" }
