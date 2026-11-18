package websettings

import (
	"fmt"
	"net/mail"
	"net/url"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Presentation is optional for legacy snapshots. Its content is never inferred
// from accounts, private projects, or provider configuration.
type Presentation struct {
	Hero         Hero              `json:"hero"`
	Founder      Founder           `json:"founder"`
	Expertise    []ContentItem     `json:"expertise"`
	Projects     []FeaturedProject `json:"projects"`
	SocialLinks  []PublicLink      `json:"social_links"`
	Capabilities []ContentItem     `json:"capabilities"`
	Trust        Trust             `json:"trust"`
	Contact      Contact           `json:"contact"`
	Header       PublicHeader      `json:"header"`
}
type Hero struct {
	Eyebrow          string   `json:"eyebrow"`
	Headline         string   `json:"headline"`
	Description      string   `json:"description"`
	ValueProposition string   `json:"value_proposition"`
	Highlights       []string `json:"highlights"`
	TrustStatement   string   `json:"trust_statement"`
	PrimaryCTA       string   `json:"primary_cta"`
	SecondaryCTA     string   `json:"secondary_cta"`
}
type Founder struct {
	Visible         bool     `json:"visible"`
	Name            string   `json:"name"`
	Title           string   `json:"title"`
	Bio             string   `json:"bio"`
	ExtendedBio     string   `json:"extended_bio"`
	Image           string   `json:"image"`
	Location        string   `json:"location"`
	Expertise       []string `json:"expertise"`
	Focus           string   `json:"focus"`
	Mission         string   `json:"mission"`
	YearsExperience *int     `json:"years_experience"`
	Availability    string   `json:"availability"`
}
type ContentItem struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Icon        string `json:"icon"`
	Order       int    `json:"order"`
	Visible     bool   `json:"visible"`
}
type FeaturedProject struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Image       string   `json:"image"`
	URL         string   `json:"url"`
	Tags        []string `json:"tags"`
	Category    string   `json:"category"`
	Order       int      `json:"order"`
	Visible     bool     `json:"visible"`
}
type PublicLink struct {
	Kind    string `json:"kind"`
	Label   string `json:"label"`
	URL     string `json:"url"`
	Order   int    `json:"order"`
	Visible bool   `json:"visible"`
}
type Trust struct {
	Visible          bool         `json:"visible"`
	Statement        string       `json:"statement"`
	Milestones       []string     `json:"milestones"`
	DocumentationURL string       `json:"documentation_url"`
	SDKLinks         []PublicLink `json:"sdk_links"`
	SupportURL       string       `json:"support_url"`
}
type Contact struct {
	Visible       bool   `json:"visible"`
	Email         string `json:"email"`
	BusinessEmail string `json:"business_email"`
	Website       string `json:"website"`
	SupportURL    string `json:"support_url"`
	Location      string `json:"location"`
	CTA           string `json:"cta"`
}
type PublicHeader struct {
	Visible        bool         `json:"visible"` // Optional identity/navigation; Sign In cannot be hidden.
	SignInLabel    string       `json:"sign_in_label"`
	Navigation     []PublicLink `json:"navigation"`
	ContactVisible bool         `json:"contact_visible"`
	MobileMenu     bool         `json:"mobile_menu"`
}

func text(value string, max int) bool {
	return utf8.RuneCountInString(value) <= max && strings.IndexFunc(value, unicode.IsControl) < 0
}

// Long plain-text fields may contain paragraphs; other control characters are rejected.
func prose(value string, max int) bool {
	return utf8.RuneCountInString(value) <= max && strings.IndexFunc(value, func(r rune) bool { return unicode.IsControl(r) && r != '\n' }) < 0
}
func httpsURL(value string) bool {
	if value == "" {
		return true
	}
	u, e := url.Parse(value)
	return e == nil && u.Scheme == "https" && u.Hostname() != "" && u.User == nil && !strings.ContainsAny(value, `\ <>"`) && strings.IndexFunc(value, unicode.IsControl) < 0
}
func emailAddress(value string) bool {
	if value == "" {
		return true
	}
	a, e := mail.ParseAddress(value)
	return e == nil && a.Address == value && strings.Contains(value, "@") && text(value, 254)
}
func stringList(values []string, count, length int) bool {
	if len(values) > count {
		return false
	}
	for _, v := range values {
		if !text(v, length) || strings.TrimSpace(v) == "" {
			return false
		}
	}
	return true
}
func oneOf(value string, options ...string) bool {
	for _, v := range options {
		if value == v {
			return true
		}
	}
	return false
}
func validLinks(links []PublicLink, count int, nav bool) bool {
	if len(links) > count {
		return false
	}
	for _, l := range links {
		if !oneOf(l.Kind, "", "github", "linkedin", "x", "youtube", "instagram", "facebook", "tiktok", "website", "email") || !text(l.Label, 80) || !text(l.URL, 512) || l.Order < 0 || l.Order > 100 {
			return false
		}
		valid := httpsURL(l.URL)
		if l.Kind == "email" {
			valid = strings.HasPrefix(l.URL, "mailto:") && len(l.URL) > 7 && emailAddress(strings.TrimPrefix(l.URL, "mailto:"))
		}
		if nav && oneOf(l.URL, "#platform", "#founder", "#expertise", "#projects", "#capabilities", "#contact") {
			valid = true
		}
		if !valid || (l.Visible && (strings.TrimSpace(l.Label) == "" || l.URL == "")) {
			return false
		}
	}
	return true
}
func (p Presentation) Validate() error {
	fail := func(field string) error {
		return fmt.Errorf("presentation.%s contains invalid content, URL, length, or item count", field)
	}
	h := p.Hero
	if !text(h.Eyebrow, 100) || !text(h.Headline, 160) || !prose(h.Description, 500) || !text(h.ValueProposition, 240) || !text(h.TrustStatement, 240) || !text(h.PrimaryCTA, 40) || !text(h.SecondaryCTA, 40) || !stringList(h.Highlights, 6, 120) {
		return fail("hero")
	}
	f := p.Founder
	if !text(f.Name, 80) || !text(f.Title, 120) || !prose(f.Bio, 500) || !prose(f.ExtendedBio, 2000) || !text(f.Location, 120) || !prose(f.Focus, 320) || !prose(f.Mission, 500) || !text(f.Availability, 160) || !stringList(f.Expertise, 8, 80) || (f.YearsExperience != nil && (*f.YearsExperience < 0 || *f.YearsExperience > 80)) {
		return fail("founder")
	}
	for _, list := range [][]ContentItem{p.Expertise, p.Capabilities} {
		if len(list) > 8 {
			return fail("items")
		}
		for _, v := range list {
			if !text(v.Title, 80) || !prose(v.Description, 320) || !oneOf(v.Icon, "", "code", "server", "database", "cloud", "shield", "globe", "layers") || v.Order < 0 || v.Order > 100 || (v.Visible && strings.TrimSpace(v.Title) == "") {
				return fail("items")
			}
		}
	}
	if len(p.Projects) > 6 {
		return fail("projects")
	}
	for _, v := range p.Projects {
		if !text(v.Name, 100) || !prose(v.Description, 500) || !text(v.Category, 80) || !text(v.URL, 512) || !httpsURL(v.URL) || !stringList(v.Tags, 6, 40) || v.Order < 0 || v.Order > 100 || (v.Visible && strings.TrimSpace(v.Name) == "") {
			return fail("projects")
		}
	}
	if !validLinks(p.SocialLinks, 12, false) || !validLinks(p.Header.Navigation, 6, true) || !validLinks(p.Trust.SDKLinks, 4, false) {
		return fail("links")
	}
	t := p.Trust
	if !prose(t.Statement, 500) || !stringList(t.Milestones, 6, 160) || !text(t.DocumentationURL, 512) || !httpsURL(t.DocumentationURL) || !text(t.SupportURL, 512) || !httpsURL(t.SupportURL) {
		return fail("trust")
	}
	c := p.Contact
	if !emailAddress(c.Email) || !emailAddress(c.BusinessEmail) || !text(c.Website, 512) || !httpsURL(c.Website) || !text(c.SupportURL, 512) || !httpsURL(c.SupportURL) || !text(c.Location, 120) || !text(c.CTA, 120) || !text(p.Header.SignInLabel, 40) {
		return fail("contact or header")
	}
	return nil
}

func visibleLinks(values []PublicLink) []PublicLink {
	result := []PublicLink{}
	for _, v := range values {
		if v.Visible {
			result = append(result, v)
		}
	}
	return result
}

// Public copies before filtering so reading a public projection cannot alter a
// draft or a historical snapshot that shares the same pointer/slice backing.
func (p Presentation) Public() *Presentation {
	if !p.Founder.Visible {
		p.Founder = Founder{}
	}
	items := func(values []ContentItem) []ContentItem {
		result := []ContentItem{}
		for _, v := range values {
			if v.Visible {
				result = append(result, v)
			}
		}
		return result
	}
	p.Expertise = items(p.Expertise)
	p.Capabilities = items(p.Capabilities)
	projects := []FeaturedProject{}
	for _, v := range p.Projects {
		if v.Visible {
			projects = append(projects, v)
		}
	}
	p.Projects = projects
	p.SocialLinks = visibleLinks(p.SocialLinks)
	if !p.Trust.Visible {
		p.Trust = Trust{}
	} else {
		p.Trust.SDKLinks = visibleLinks(p.Trust.SDKLinks)
	}
	if !p.Contact.Visible {
		p.Contact = Contact{}
	}
	if !p.Header.Visible {
		p.Header.Navigation = nil
	} else {
		p.Header.Navigation = visibleLinks(p.Header.Navigation)
	}
	return &p
}
