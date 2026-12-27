package projects

import "testing"

func TestAMessageAddressesAMemberOfTheTeamByName(t *testing.T) {
	p := Project{Persona: "engineer", Team: []string{"architect", "reviewer"}}
	names := map[string]string{"engineer": "Šéf vývoje", "architect": "Reviewer", "reviewer": "Boss"}
	for text, want := range map[string]string{
		"architect: sketch the API":  "architect",
		"@reviewer look at #12":      "reviewer",
		"Architect, what do you say": "architect",
		"engineer:fix it":            "engineer",
		"architect sketch the API":   "",
		"tester: run it":             "",
		"Fix the login page":         "",
		"Boss: how is it going?":     "reviewer",
		"@boss how is it going?":     "reviewer",
		"boss how is it going?":      "",
		"Bossy: how is it going?":    "",
		"šéf vývoje, fix it":         "engineer",
		"reviewer: an id goes first": "reviewer",
		"Boss":                       "",
	} {
		got, ok := p.Addressee(text, names)
		if ok != (want != "") || (ok && got != want) {
			t.Errorf("%q: got %q %v, want %q", text, got, ok, want)
		}
	}
}
