package websettings

import (
	"encoding/json"
	"github.com/google/uuid"
	"reflect"
	"strings"
	"testing"
)

func TestPresentationValidation(t *testing.T) {
	for _, url := range []string{"javascript:alert(1)", "data:text/html,x", "http://example.test", "//example.test", "https://user:pass@example.test", "https://example.test/\nscript", `https://example.test/\bad`} {
		t.Run(url, func(t *testing.T) {
			s := Defaults()
			s.Presentation = &Presentation{Projects: []FeaturedProject{{URL: url}}}
			if s.Validate() == nil {
				t.Fatal("unsafe URL accepted")
			}
		})
	}
	cases := []Presentation{
		{Founder: Founder{Image: "https://example.test/image.png"}},
		{Projects: []FeaturedProject{{Image: uuid.NewString() + "private"}}},
		{Expertise: []ContentItem{{Title: "Example", Icon: "<svg>"}}},
		{SocialLinks: []PublicLink{{Kind: "unknown"}}},
		{SocialLinks: []PublicLink{{Kind: "email", URL: "mailto:invalid"}}},
		{Hero: Hero{Headline: strings.Repeat("x", 161)}},
		{Projects: make([]FeaturedProject, 7)},
		{Contact: Contact{Email: "Private Person <x@example.test>"}},
		{Header: PublicHeader{Navigation: []PublicLink{{URL: "#arbitrary"}}}},
	}
	for i, p := range cases {
		s := Defaults()
		s.Presentation = &p
		if s.Validate() == nil {
			t.Fatalf("invalid case %d accepted", i)
		}
	}
	good := Defaults()
	good.Presentation = &Presentation{SocialLinks: []PublicLink{{Kind: "email", Label: "Email", URL: "mailto:hello@example.test", Visible: true}}, Header: PublicHeader{Navigation: []PublicLink{{Label: "About", URL: "#founder", Visible: true}}}}
	if err := good.Validate(); err != nil {
		t.Fatal(err)
	}
}
func TestPresentationPublicProjection(t *testing.T) {
	hiddenImage := uuid.NewString()
	visibleImage := uuid.NewString()
	p := &Presentation{Founder: Founder{Name: "Private founder", Image: hiddenImage}, Contact: Contact{Email: "private@example.test"}, Trust: Trust{Statement: "Private milestone", SDKLinks: []PublicLink{{Label: "Private SDK"}}},
		Projects: []FeaturedProject{{Name: "Private project", Image: hiddenImage}, {Name: "Public project", Image: visibleImage, Visible: true}}, Expertise: []ContentItem{{Title: "Private expertise"}, {Title: "Public expertise", Visible: true}},
		SocialLinks: []PublicLink{{Label: "Private social", URL: "https://example.test/private"}}, Header: PublicHeader{Navigation: []PublicLink{{Label: "Private navigation", URL: "https://example.test/private"}}}}
	s := Defaults()
	s.Presentation = p
	before, _ := json.Marshal(s)
	pub := s.Public()
	after, _ := json.Marshal(s)
	raw, _ := json.Marshal(pub)
	if string(before) != string(after) || strings.Contains(string(raw), "Private") || strings.Contains(string(raw), "private@") || strings.Contains(string(raw), hiddenImage) {
		t.Fatal("public projection leaked hidden content or mutated the source")
	}
	if !reflect.DeepEqual(pub.AssetIDs(), []string{visibleImage}) {
		t.Fatal("hidden images exposed")
	}
	p.Founder.Visible = true
	p.Contact.Visible = true
	p.Trust.Visible = true
	published := s.Public()
	if published.Presentation.Founder.Name != "Private founder" || published.Presentation.Contact.Email != "private@example.test" {
		t.Fatal("explicit public visibility lost")
	}
}
func TestLegacyWebsiteSnapshots(t *testing.T) {
	s := Defaults()
	if err := json.Unmarshal([]byte(`{"name":"Existing custom brand","owner_name":"Private owner"}`), &s); err != nil {
		t.Fatal(err)
	}
	if s.Presentation != nil || s.Public().OwnerName != "" || s.Name != "Existing custom brand" {
		t.Fatal("legacy snapshot changed")
	}
	if err := s.Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestLogoOnlyBrandingAndDimensions(t *testing.T) {
	s := Defaults()
	s.Name = ""
	if s.Validate() == nil {
		t.Fatal("blank name without main logo accepted")
	}
	s.Icon = uuid.NewString()
	if s.Validate() == nil {
		t.Fatal("brand mark cannot replace a main logo for validation")
	}
	s.Logo = "not-an-asset"
	if s.Validate() == nil {
		t.Fatal("invalid main asset accepted")
	}
	s.Logo = uuid.NewString()
	if err := s.Validate(); err != nil {
		t.Fatal(err)
	}
	s.LogoDimensions = &LogoDimensions{HeaderWidth: 240, HeaderHeight: 64, LoginWidth: 360, LoginHeight: 96}
	if err := s.Validate(); err != nil {
		t.Fatal(err)
	}
	s.LogoDimensions.HeaderWidth = 401
	if s.Validate() == nil {
		t.Fatal("unbounded header logo accepted")
	}
}
