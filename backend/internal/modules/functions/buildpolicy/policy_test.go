package buildpolicy

import (
	"strings"
	"testing"
	"time"
)

func fixturePolicy(language string) Policy {
	engine, _ := PolicySHA256(language, "amd64")
	tools := map[string]string{}
	s, _ := Steps(language)
	for _, v := range s {
		tools[v.Argv[0]] = strings.Repeat("1", 64)
	}
	templates := map[string]string{}
	for _, name := range RequiredTemplates(language) {
		templates[name] = strings.Repeat("2", 64)
	}
	return Policy{Schema: PolicySchema, RuntimeID: "fixture-runtime", Language: language, OS: "linux", Arch: "amd64", BudgetSchema: "superso.functions.build-reservation/2", EnginePolicySHA256: engine, TargetRuntimeImageSHA256: strings.Repeat("3", 64), TargetAdapterSHA256: strings.Repeat("4", 64), BuilderSHA256: strings.Repeat("5", 64), Tools: tools, Templates: templates, CacheInventorySHA256: strings.Repeat("6", 64), EvidenceSHA256: strings.Repeat("7", 64), NotBefore: time.Unix(1700000000, 0).UTC(), ExpiresAt: time.Unix(1700003600, 0).UTC()}
}
func TestLegacyVectors(t *testing.T) {
	vectors := map[string][2]string{
		"javascript": {"8ebb6ef6ba7ea4a908ae122eddd748dacf9679c7919c107796a5cdcb221790c9", "a24b9887ab016bd6e6f255799055ec4c4012d5b759c480b444a545005bd17dee"},
		"typescript": {"7ca4398673c0fa134820a549383f0cf0aab89d50a12d5ec98fc74235246caf9c", "32c4f01fc3ac56064e1a51c01cf83ab9852bcf25f502e3eacd8568de783cb533"},
		"python":     {"d625afedee47b01a5593628eb6519521b1c2e94094ff7b713e7b38f6f2791913", "a57257ba4a89144ceba1740cc995939a260a074b060578d0423502ec06f893cc"},
		"go":         {"7e9aea9c8139ff53673ae0123b44748c8db688a55e60ce571cf19ce0eff6c296", "98af23fb851c6d95e7e1d8319d0402b47412059aad126c534e5e197d083a16ed"},
		"dart":       {"6ffcd8f398c91cdedccad1196e9b1e98b285b4a9426a830ba4f87c248bf39e56", "7111a9e941236b7393efefedb7f6e06643745b70578b335e73aabded6e783365"},
	}
	for lang, want := range vectors {
		t.Run(lang, func(t *testing.T) {
			p := fixturePolicy(lang)
			h, e := ProfileSHA256(p)
			if e != nil || h != want[1] || p.EnginePolicySHA256 != want[0] {
				t.Fatal("legacy hash changed", e)
			}
		})
	}
}
func TestV2CompositeBindsEveryImmutableDomain(t *testing.T) {
	p := fixturePolicy("go")
	p.Schema = PolicySchemaV2
	p.BudgetSchema = BudgetV3
	p.BuildRootSHA256 = strings.Repeat("8", 64)
	baseline, e := ProfileSHA256(p)
	if baseline != "62cdec85903f7ffcc4c6a5e7cf9be31357f4e525b44abfa83eb6ba27e888d3c0" {
		t.Fatal("versioned composite/resource contract drift", baseline)
	}
	if e != nil {
		t.Fatal(e)
	}
	mutations := map[string]func(*Policy){"build-root": func(p *Policy) { p.BuildRootSHA256 = strings.Repeat("9", 64) }, "target-image": func(p *Policy) { p.TargetRuntimeImageSHA256 = strings.Repeat("9", 64) }, "target-adapter": func(p *Policy) { p.TargetAdapterSHA256 = strings.Repeat("9", 64) }, "builder": func(p *Policy) { p.BuilderSHA256 = strings.Repeat("9", 64) }, "cache": func(p *Policy) { p.CacheInventorySHA256 = strings.Repeat("9", 64) }, "tool": func(p *Policy) { p.Tools["/superso/bin/go"] = strings.Repeat("9", 64) }, "template": func(p *Policy) { p.Templates["go-main.go"] = strings.Repeat("9", 64) }}
	for name, mutate := range mutations {
		t.Run(name, func(t *testing.T) {
			other := Clone(p)
			mutate(&other)
			h, e := ProfileSHA256(other)
			if e != nil || h == baseline {
				t.Fatal("immutable domain omitted", h, e)
			}
		})
	}
	p.EvidenceSHA256 = strings.Repeat("a", 64)
	p.NotBefore = p.NotBefore.Add(time.Hour)
	p.ExpiresAt = p.ExpiresAt.Add(time.Hour)
	if h, e := ProfileSHA256(p); e != nil || h != baseline {
		t.Fatal("rotating qualification changed immutable image identity", e)
	}
}
func TestPolicyVersionsDoNotBlend(t *testing.T) {
	p := fixturePolicy("javascript")
	p.BudgetSchema = BudgetV3
	if Validate(p) == nil {
		t.Fatal("legacy policy reinterpreted as v3")
	}
	p.Schema = PolicySchemaV2
	if Validate(p) == nil {
		t.Fatal("new policy missing build root accepted")
	}
	p.BuildRootSHA256 = strings.Repeat("a", 64)
	if Validate(p) != nil {
		t.Fatal("valid explicit new profile denied")
	}
	p.BudgetSchema = "superso.functions.build-reservation/2"
	if Validate(p) == nil {
		t.Fatal("v2 composite accepted old budget")
	}
}
