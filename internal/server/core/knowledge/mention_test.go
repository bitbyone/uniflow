package knowledge

import (
	"slices"
	"strings"
	"testing"
)

func TestATextMentionsByAnAtSign(t *testing.T) {
	for text, want := range map[string]string{
		"Read @api-docs/login.md. Then @wiki, and (@code-review).": "[api-docs/login.md] [wiki] [code-review]",
		"@first @second/":             "[first] [second]",
		"Mail jan@example.com":        "",
		"`@příručka/úvod.md`":         "[příručka/úvod.md]",
		"@@twice, a/@b and @ alone":   "",
		"See @conventions.md - it is": "[conventions.md]",
	} {
		var got []string
		same := mentions(text, func(name string) (string, bool) { got = append(got, "["+name+"]"); return "", false })
		if strings.Join(got, " ") != want || same != text {
			t.Errorf("%q: %v, %q", text, got, same)
		}
	}
}

func TestADocumentLinksToOthersOfItsRepository(t *testing.T) {
	text := "[a](../b/c.md#part) [same](./d.md 'title') [web](https://x.y/z.md) [root](/r.md) [out](../../../o.md) ![i](i.png)\n" +
		"[ref]: e%20f.md\n```\n[code](no.md)\n```\n[mail](mailto:x@y.md)"
	if got := linked("docs/api/x.md", []byte(text)); !slices.Equal(got, []string{"docs/b/c.md", "docs/api/d.md", "docs/api/e f.md"}) {
		t.Fatalf("links %q", got)
	}
}

func TestARenamedThingKeepsItsMentions(t *testing.T) {
	got, changed := Rename("Read @api/x.md, @api and @api2; not api.", "api", "docs")
	if !changed || got != "Read @docs/x.md, @docs and @api2; not api." {
		t.Fatalf("%v %q", changed, got)
	}
	if got, _ := Rename("@rules and @rules.md", "rules.md", "law.md"); got != "@law.md and @law.md" {
		t.Fatalf("%q", got)
	}
}
