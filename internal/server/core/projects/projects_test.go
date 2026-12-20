package projects

import "testing"

func TestAMessageAddressesAMemberOfTheTeamByName(t *testing.T) {
	p := Project{Persona: "engineer", Team: []string{"architect", "reviewer"}}
	for text, want := range map[string]string{
		"architect: sketch the API":  "architect",
		"@reviewer look at #12":      "reviewer",
		"Architect, what do you say": "architect",
		"engineer:fix it":            "engineer",
		"architect sketch the API":   "",
		"tester: run it":             "",
		"Fix the login page":         "",
	} {
		got, ok := p.Addressee(text)
		if ok != (want != "") || (ok && got != want) {
			t.Errorf("%q: got %q %v, want %q", text, got, ok, want)
		}
	}
}
