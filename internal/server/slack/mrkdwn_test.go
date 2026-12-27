package slack

import "testing"

func TestMarkdownIsWrittenAsSlackDoes(t *testing.T) {
	for md, want := range map[string]string{
		"• **playground**: repo":                       "• *playground*: repo",
		"v **playground**u":                            "v *playground*\u200bu",
		"**a** and **b**":                              "*a* and *b*",
		"*slowly* and ~~never~~":                       "_slowly_ and ~never~",
		"**all *of* it**":                              "*all _of_ it*",
		"__init__ and snake_case_name":                 "*init* and snake_case_name",
		"2 * 3 * 4":                                    "2 * 3 * 4",
		"## What **now**?":                             "*What now?*",
		"- one\n  * two\n1. three":                     "• one\n  • two\n1. three",
		"- [x] done\n- [ ] not":                        "☑ done\n☐ not",
		"> **said**":                                   "> *said*",
		"see [the *PR*](https://x.y/a_b?c&d)":          "see <https://x.y/a_b?c&amp;d|the *PR*>",
		"https://x.y/a**b":                             "https://x.y/a**b",
		"**https://x.y/a**":                            "*https://x.y/a*",
		"<https://x.y|there>":                          "<https://x.y|there>",
		"`**kwargs` of List<T> & <!channel>":           "`**kwargs` of List&lt;T&gt; &amp; &lt;!channel&gt;",
		"```go\na := **p // <x>\n```\n**b**":           "```\na := **p // &lt;x&gt;\n```\n*b*",
		"| A | Long |\n|---|:--|\n| **bc** | d |\nend": "```\nA   Long\nbc  d\n```\nend",
	} {
		if got := mrkdwn(md); got != want {
			t.Errorf("%q\n got %q\nwant %q", md, got, want)
		}
	}
}
