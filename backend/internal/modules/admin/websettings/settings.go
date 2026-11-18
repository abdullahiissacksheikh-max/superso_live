// Package websettings manages the public developer login presentation.
package websettings

import (
	"fmt"
	"net/mail"
	"net/url"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/google/uuid"
)

type LogoDimensions struct {
	HeaderWidth  int `json:"header_width"`
	HeaderHeight int `json:"header_height"`
	LoginWidth   int `json:"login_width"`
	LoginHeight  int `json:"login_height"`
}

type Settings struct {
	LogoDimensions *LogoDimensions `json:"logo_dimensions,omitempty"`

	Favicon             *string       `json:"favicon,omitempty"` // nil preserves this setting for legacy clients; empty removes it.
	Presentation        *Presentation `json:"presentation,omitempty"`
	Name                string        `json:"name"`
	Description         string        `json:"description"`
	Logo                string        `json:"logo"`
	AlternateLogo       string        `json:"alternate_logo"`
	Icon                string        `json:"icon"`
	BackgroundImage     string        `json:"background_image"`
	Accent              string        `json:"accent"`
	Theme               string        `json:"theme"`
	Background          string        `json:"background"`
	Surface             string        `json:"surface"`
	InputStyle          string        `json:"input_style"`
	BorderStyle         string        `json:"border_style"`
	Radius              int           `json:"radius"`
	LogoSize            int           `json:"logo_size"`
	LogoPlacement       string        `json:"logo_placement"`
	Heading             string        `json:"heading"`
	SupportingText      string        `json:"supporting_text"`
	SecondaryText       string        `json:"secondary_text"`
	Announcement        string        `json:"announcement"`
	Footer              string        `json:"footer"`
	OwnerPublic         bool          `json:"owner_public"`
	OwnerName           string        `json:"owner_name"`
	OwnerEmail          string        `json:"owner_email"`
	OwnerIntro          string        `json:"owner_intro"`
	OwnerAvatar         string        `json:"owner_avatar"`
	ContactLink         string        `json:"contact_link"`
	HeadingFont         string        `json:"heading_font"`
	BodyFont            string        `json:"body_font"`
	FormFont            string        `json:"form_font"`
	HeadingWeight       int           `json:"heading_weight"`
	BodyWeight          int           `json:"body_weight"`
	FormWeight          int           `json:"form_weight"`
	HeadingSize         int           `json:"heading_size"`
	TextSize            int           `json:"text_size"`
	LetterSpacing       int           `json:"letter_spacing"`
	Layout              string        `json:"layout"`
	Animation           string        `json:"animation"`
	LogoAnimation       bool          `json:"logo_animation"`
	DecorativeAnimation bool          `json:"decorative_animation"`
}

func Defaults() Settings {
	return Settings{
		Name: "Superso Live", Heading: "Welcome back",
		Accent: "#8b8dff", Theme: "dark", Background: "gradient", Surface: "glass", InputStyle: "outline", BorderStyle: "subtle",
		Radius: 20, LogoSize: 48, LogoPlacement: "start", HeadingSize: 44, TextSize: 16, Layout: "branded", Animation: "slide",
		HeadingFont: "sans", BodyFont: "sans", FormFont: "sans", HeadingWeight: 700, BodyWeight: 400, FormWeight: 500,
	}
}

// Public returns a copy that contains no private contact values.
func (s Settings) Public() Settings {
	if s.Presentation != nil {
		s.Presentation = s.Presentation.Public()
	}
	if !s.OwnerPublic {
		s.OwnerName, s.OwnerEmail, s.OwnerIntro, s.OwnerAvatar, s.ContactLink = "", "", "", "", ""
	}
	return s
}

// AssetIDs returns only the asset IDs present in this snapshot. Call Public first when serving anonymously.
func (s Settings) AssetIDs() []string {
	ids := make([]string, 0, 5)
	for _, id := range []string{s.Logo, s.AlternateLogo, s.Icon, s.BackgroundImage, s.OwnerAvatar, s.FaviconID()} {
		if id != "" {
			ids = append(ids, id)
		}
	}
	if s.Presentation != nil {
		if s.Presentation.Founder.Image != "" {
			ids = append(ids, s.Presentation.Founder.Image)
		}
		for _, project := range s.Presentation.Projects {
			if project.Image != "" {
				ids = append(ids, project.Image)
			}
		}
	}
	return ids
}

var hexColor = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

func (s Settings) Validate() error {
	if d := s.LogoDimensions; d != nil {
		if d.HeaderWidth < 24 || d.HeaderWidth > 400 || d.HeaderHeight < 24 || d.HeaderHeight > 120 || d.LoginWidth < 24 || d.LoginWidth > 600 || d.LoginHeight < 24 || d.LoginHeight > 200 {
			return fmt.Errorf("logo dimensions exceed supported bounds")
		}
	}

	if s.Presentation != nil {
		if err := s.Presentation.Validate(); err != nil {
			return err
		}
	}
	for _, t := range []struct {
		key, val string
		max      int
		required bool
	}{
		{"name", s.Name, 80, s.Logo == ""}, {"description", s.Description, 240, false}, {"heading", s.Heading, 120, true},
		{"supporting_text", s.SupportingText, 320, false}, {"secondary_text", s.SecondaryText, 320, false}, {"announcement", s.Announcement, 160, false},
		{"footer", s.Footer, 240, false}, {"owner_name", s.OwnerName, 80, false}, {"owner_email", s.OwnerEmail, 254, false},
		{"owner_intro", s.OwnerIntro, 320, false}, {"contact_link", s.ContactLink, 512, false},
	} {
		if (t.required && strings.TrimSpace(t.val) == "") || utf8.RuneCountInString(t.val) > t.max || strings.IndexFunc(t.val, unicode.IsControl) >= 0 {
			return fmt.Errorf("%s is required or exceeds its allowed length or characters", t.key)
		}
	}
	if s.OwnerEmail != "" {
		a, err := mail.ParseAddress(s.OwnerEmail)
		if err != nil || a.Address != s.OwnerEmail || !strings.Contains(a.Address, "@") {
			return fmt.Errorf("owner_email must be a valid email address")
		}
	}
	if s.ContactLink != "" {
		u, err := url.Parse(s.ContactLink)
		if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || strings.ContainsAny(s.ContactLink, `\ <>"`) {
			return fmt.Errorf("contact_link must be an HTTPS URL")
		}
	}
	if !hexColor.MatchString(s.Accent) {
		return fmt.Errorf("accent must be a six-digit hex color")
	}
	for _, v := range []struct {
		key, val string
		allowed  []string
	}{
		{"theme", s.Theme, []string{"dark", "light"}}, {"background", s.Background, []string{"solid", "gradient"}},
		{"surface", s.Surface, []string{"solid", "glass"}}, {"input_style", s.InputStyle, []string{"solid", "outline"}},
		{"border_style", s.BorderStyle, []string{"none", "subtle"}}, {"logo_placement", s.LogoPlacement, []string{"start", "center"}},
		{"heading_font", s.HeadingFont, []string{"sans", "serif", "mono"}}, {"body_font", s.BodyFont, []string{"sans", "serif", "mono"}},
		{"form_font", s.FormFont, []string{"sans", "serif", "mono"}}, {"layout", s.Layout, []string{"centered", "split", "branded"}},
		{"animation", s.Animation, []string{"none", "fade", "slide"}},
	} {
		valid := false
		for _, allowed := range v.allowed {
			if v.val == allowed {
				valid = true
				break
			}
		}
		if !valid {
			return fmt.Errorf("%s is not a supported option", v.key)
		}
	}
	for _, v := range []struct {
		key           string
		val, min, max int
	}{
		{"radius", s.Radius, 0, 32}, {"logo_size", s.LogoSize, 24, 96}, {"heading_size", s.HeadingSize, 24, 64},
		{"text_size", s.TextSize, 12, 24}, {"letter_spacing", s.LetterSpacing, -2, 4},
	} {
		if v.val < v.min || v.val > v.max {
			return fmt.Errorf("%s must be between %d and %d", v.key, v.min, v.max)
		}
	}
	for _, weight := range []int{s.HeadingWeight, s.BodyWeight, s.FormWeight} {
		if weight < 400 || weight > 700 || weight%100 != 0 {
			return fmt.Errorf("font weights must be 400, 500, 600, or 700")
		}
	}
	for _, id := range s.AssetIDs() {
		parsed, err := uuid.Parse(id)
		if err != nil || parsed == uuid.Nil || parsed.String() != id {
			return fmt.Errorf("asset references must be uploaded image IDs")
		}
	}
	return nil
}

// FaviconID leaves older snapshots unchanged and makes removal explicit.
func (s Settings) FaviconID() string {
	if s.Favicon == nil {
		return ""
	}
	return *s.Favicon
}

const FaviconTransform = "f_png,c_fit,w_64,h_64/"

func IsFaviconAsset(location string) bool {
	u, e := url.Parse(location)
	return e == nil && u.Scheme == "https" && u.Host == "res.cloudinary.com" && strings.Contains(u.Path, "/image/upload/"+FaviconTransform)
}
