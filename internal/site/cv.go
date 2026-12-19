package site

import (
	"strings"
	"time"
)

// This file is the résumé at /cv/ and /cv.pdf. Skills come from config.go.

type Role struct {
	Title    string
	From, To string // "2024-04"; an empty To means present
	Points   []string
}

type Job struct {
	Org, Location string
	Roles         []Role // most recent first
}

type Project struct{ Title, Role, Description, Link string }

type Education struct{ School, Degree, From, To string }

type CV struct {
	Headline, Summary string
	Contacts          []Link // an empty Href renders as plain text
	Jobs              []Job
	Education         []Education
	Projects          []Project
	Languages         []Pair
}

// monthYear turns "2024-04" into "Apr 2024".
func monthYear(s string) (string, error) {
	d, err := time.Parse("2006-01", s)
	return d.Format("Jan 2006"), err
}

// linkText is a link without its scheme.
func linkText(href string) string {
	return strings.TrimSuffix(strings.TrimPrefix(href, "https://"), "/")
}

var cv = CV{
	Headline: "Marketing Technology · Tag Management & Data Collection Engineering",
	Summary:  "Marketing technology specialist with 5+ years building data collection for enterprise websites (ALDI, Dyson) on Adobe and Google stacks. I design tag management architecture, not just pixel deployments: SPA route tracking, consent abstraction layers, batched event delivery, and campaign attribution that feeds business systems. I work in JavaScript and TypeScript, build my own tooling (an MCP server for Google Tag Manager, Adobe API clients), and write about the work on my blog.",
	Contacts: []Link{
		{Label: "Kraków, Poland"},
		{Label: "paolo@paolobietolini.com", Href: "mailto:paolo@paolobietolini.com"},
		{Label: "+48 882 732 086", Href: "tel:+48882732086"},
		{Label: "linkedin.com/in/paolobietolini", Href: "https://www.linkedin.com/in/paolobietolini"},
		{Label: "github.com/paolobietolini", Href: "https://github.com/paolobietolini"},
	},
	Education: []Education{
		{"University of Rome Tor Vergata", "Bachelor's Degree, Humanistic Studies", "2007", "2012"},
	},
	Languages: []Pair{{"Italian", "Native"}, {"English", "C1"}},
	Jobs: []Job{
		{
			Org:      "ALDI Tech Hub",
			Location: "Kraków, Poland",
			Roles: []Role{
				{
					Title: "Technical Digital Analyst",
					From:  "2024-04",
					To:    "",
					Points: []string{
						"Re-architected tag management for the move to a new CMS and a Next.js single-page application: patched the History API to publish route changes through a pub/sub layer exposed on globalThis, with ID-based deduplication of page views.",
						"Built a consent abstraction layer between the cookie banner and the tags, so a CMP change means updating one listener instead of every tag.",
						"Rewrote click tracking around a batched event queue that flushes at N events, on page exit or on tab change, to reduce analytics server calls.",
						"Designed first-click campaign attribution for HR recruitment pages (localStorage, 30-day window), passing campaign source into HR's recruitment software so they can tie applications to campaigns.",
						"Consolidated analytics across 7 ALDI showcase websites, standardizing Adobe Analytics taxonomies and reporting for consistent cross-market measurement.",
					},
				},
			},
		},
		{
			Org:      "Dyson",
			Location: "Kraków, Poland",
			Roles: []Role{
				{
					Title: "Senior Digital Analyst",
					From:  "2023-04",
					To:    "2024-04",
					Points: []string{
						"Owned analytics implementation for 19 of ~40 markets, running GA4 and Adobe Analytics in parallel.",
						"Carried out the migration from Google Tag Manager to Adobe Tags hands-on, moving the tracking logic between platforms.",
						"Wrote the data layer specification and developer documentation, and worked with product teams to define what to track.",
					},
				},
				{
					Title: "Digital Analyst",
					From:  "2022-04",
					To:    "2023-04",
					Points: []string{
						"Reported on traffic, user behaviour and conversion from Google Analytics and Adobe Analytics.",
					},
				},
			},
		},
		{
			Org:      "Cognizant",
			Location: "Kraków, Poland",
			Roles: []Role{
				{
					Title: "Subject Matter Expert, Google Technical Solutions EMEA (TVC)",
					From:  "2022-01",
					To:    "2022-04",
					Points: []string{
						"Provided technical troubleshooting and solution design for complex Google Analytics and Tag Manager implementations across diverse technology stacks.",
					},
				},
				{
					Title: "Web Implementation Specialist, Senior Process Executive",
					From:  "2021-03",
					To:    "2022-01",
					Points: []string{
						"Implemented Google Ads, Analytics, Merchant Center and Tag Manager for advertisers on WordPress, PrestaShop, Magento, Joomla, Shoper and IAI.",
					},
				},
			},
		},
	},
	Projects: []Project{
		{
			Title:       "Google Tag Manager MCP server",
			Description: "MCP server that lets AI assistants manage Google Tag Manager through the GTM API.",
			Link:        "https://github.com/paolobietolini/gtm-mcp-server",
		},
		{
			Title:       "DataMates",
			Role:        "Co-organiser",
			Description: "Italian practitioner community on tracking, analytics and data engineering: free live sessions on YouTube and a Discord server. One of four organisers; hosted Episode 0, on MCP and AI-assisted Google Tag Manager audits.",
			Link:        "https://datamates.it/",
		},
		{
			Title:       "adobe-api-clients",
			Role:        "In progress",
			Description: "TypeScript clients for Adobe developer APIs on Node.js. Server-to-server IMS auth with token caching, shared in-flight requests and atomic cache writes, tested with a mocked fetch. Adobe Tags (Reactor) and Analytics modules on the roadmap.",
			Link:        "https://github.com/paolobietolini/adobe-api-clients",
		},
		{
			Title:       "Blog",
			Description: "Writing on tag management, tracking architecture and the engineering behind it.",
			Link:        "https://paolobietolini.com/",
		},
	},
}
