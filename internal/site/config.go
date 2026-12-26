package site

// This file is the site's content that is not a post: edit it like a config file.

const origin = "https://paolobietolini.com"

type Link struct {
	Label, Href string
	Rel         string
	Accent      bool
}

type Pair struct{ Label, Value string }

type Skill struct {
	Label string
	Items []string
}

type Contact struct{ Pitch, Note, Label, Href string }

type Handbook struct {
	Title, Description, Tag string // posts with Tag link to the handbook
	PDF, Cover, Image, Repo string
	Details                 string
	Chapters                []Pair
}

type Config struct {
	Name, Tagline, Description string
	Intro, About               []string // one string per paragraph
	Nav, Socials               []Link
	Facts                      []Pair
	Skills                     []Skill
	Contact                    Contact
	Handbook                   Handbook
}

var config = Config{
	Name:        "Paolo Bietolini",
	Tagline:     "digital analytics · martech · measurement",
	Description: "Enterprise digital analytics and MarTech engineering.",
	Intro: []string{
		`Hi, I'm Paolo. MarTech Engineer and Tracking Specialist.
I work with data in marketing since 2018 and I like technology,
coding, privacy and learn how the world works.`,
		`I lift heavy circles, cook and make bread.`,
		`The blog is in English, sometimes in Italian.`,
	},
	Nav: []Link{
		{Label: "Posts", Href: "/posts/"},
		{Label: "About", Href: "/#about"},
		{Label: "Tags", Href: "/tags/"},
		{Label: "Resumé", Href: "/cv/"},
		{Label: "Contact", Href: "mailto:hello@paolobietolini.com", Accent: true},
	},
	Socials: []Link{
		{Label: "GitHub", Href: "https://github.com/paolobietolini"},
		{Label: "LinkedIn", Href: "https://www.linkedin.com/in/paolobietolini"},
		{Label: "Mastodon", Href: "https://hachyderm.io/@pbn", Rel: "me"},
		{Label: "BlueSky", Href: "https://bsky.app/profile/paolobietolini.com"},
		{Label: "MacchinaZero", Href: "https://macchinazero.com/u/pbn"},
	},
	Facts: []Pair{
		{"Focus", "GA4 · server-side GTM · consent mode · Adobe Tags · Adobe Analytics"},
		{"Also", "data layer design · BigQuery · tracking audits"},
		{"Writing", "English and Italian"},
		{"Based in", "Kraków, Poland"},
	},
	About: []string{
		`I design and fix measurement setups: data layers, GTM web and server-side
containers, GA4 and consent. I care about how the data flows underneath,
not which button to click.`,
		`Lately I'm also learning C, which is where the hexdump and Game of Life
posts come from.`,
	},
	Skills: []Skill{
		{"Analytics", []string{"GA4", "Adobe Analytics", "BigQuery"}},
		{"Tag management", []string{"Google Tag Manager", "Adobe Tags", "Google Tag Gateway", "Consent Mode v2"}},
		{"Engineering", []string{"JavaScript", "TypeScript", "C", "Docker"}},
	},
	Contact: Contact{
		Pitch: "Need your tracking audited, rebuilt or explained?",
		Note:  "I usually reply within a few days.",
		Label: "hello@paolobietolini.com",
		Href:  "mailto:hello@paolobietolini.com",
	},
	Handbook: Handbook{
		Title:       "Server-side GTM in production",
		Description: "A handbook for looking after a tagging server, worked through with one newsletter sign-up form.",
		Tag:         "sgtm-handbook",
		PDF:         "/sgtm-handbook.pdf",
		Cover:       "/images/handbook/cover.png",
		Image:       "/images/handbook/og.png",
		Repo:        "https://github.com/paolobietolini/sgtm-handbook",
		Details:     "PDF · 43 pages · 1 MB · free, no email needed",
		Chapters: []Pair{
			{"Agree", "What counts, and who may receive it"},
			{"Run", "The service, its settings and its updates"},
			{"Release", "Changing the container and undoing it"},
			{"Test", "Six cases, by hand and automated"},
			{"Watch", "Comparing, rejecting, counting and alerting"},
			{"Respond", "What to check when the numbers look wrong"},
		},
	},
}

// labels are the UI strings on post pages; they follow the post's language, except Translation, which
// is written in the language it links to.
var labels = map[string]struct{ Contents, Previous, Next, Translation, Handbook string }{
	"en": {"Contents", "Previous post", "Next post", "Versione italiana",
		"The series is also a free handbook, for doing the work"},
	"it": {"Indice", "Articolo precedente", "Articolo successivo", "English version",
		"La serie è anche un handbook gratuito, in inglese"},
}

// Robots listed by name in robots.txt.
var (
	allowedBots = []string{"GPTBot", "OAI-SearchBot", "ChatGPT-User", "ClaudeBot", "Claude-SearchBot", "Claude-User",
		"PerplexityBot", "Perplexity-User", "Google-Extended", "Google-CloudVertexBot", "MistralAI-User",
		"DuckAssistBot", "Applebot-Extended", "Amazonbot", "Bytespider", "CCBot"}
	blockedBots = []string{"OAI-AdsBot", "meta-externalagent", "cohere-ai"}
)
