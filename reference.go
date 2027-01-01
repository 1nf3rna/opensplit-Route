package main

type Example struct {
	Group  string `json:"group"`
	Name   string `json:"name"`
	Syntax string `json:"syntax"`
	HTML   string `json:"html"`
}

// Render each snippet independently so lists, headings and footnotes cannot
// affect neighbouring examples.
func (a *App) Reference() ([]Example, error) {
	examples := []Example{
		{"Basic", "Heading (levels 1–6)", "# Ridge", ""},
		{"Basic", "Subheading", "## Lift", ""},
		{"Basic", "Paragraphs", "Run.\n\nJump.", ""},
		{"Basic", "Line break", "Run.\\\nJump.", ""},
		{"Basic", "Bold", "**Split**", ""},
		{"Basic", "Italic", "*Optional*", ""},
		{"Basic", "Bold italic", "***Danger***", ""},
		{"Basic", "Block quote", "> Stay left.", ""},
		{"Basic", "Bulleted list", "- Key\n- Rope", ""},
		{"Basic", "Numbered list", "1. Climb\n2. Jump", ""},
		{"Basic", "Nested list", "- Cabin\n  - Key", ""},
		{"Basic", "Inline code", "`+jump`", ""},
		{"Basic", "Code block", "    +jump\n    -jump", ""},
		{"Basic", "Horizontal rule", "---", ""},
		{"Basic", "Heading link", "[Ridge](#ridge)", ""},
		{"Basic", "Reference link", "[Ridge][1]\n\n[1]: #ridge", ""},
		{"Basic", "Local image (alt text if missing)", "![Map](map.png)", ""},
		{"Basic", "Escape punctuation", "\\*Star\\*", ""},
		{"Extended", "Checklist", "- [x] Key\n- [ ] Rope", ""},
		{"Extended", "Strikethrough", "~~Skip~~", ""},
		{"Extended", "Table", "| Leg | Time |\n| --- | ---: |\n| Lift | 1:20 |", ""},
		{"Extended", "Fenced code", "```\n+use\n```", ""},
		{"Extended", "Heading ID", "### Ridge {#top}", ""},
		{"Extended", "Footnote", "Lift[^1]\n\n[^1]: Wait here.", ""},
		{"Extended", "Definition list", "PB\n: Personal best", ""},
		{"HTML", "Keyboard key", "<kbd>Shift</kbd>", ""},
		{"HTML", "Highlight", "<mark>Split</mark>", ""},
		{"HTML", "Underline", "<u>Left</u>", ""},
		{"HTML", "Inserted text", "<ins>New</ins>", ""},
		{"HTML", "Small text", "<small>Optional</small>", ""},
		{"HTML", "Abbreviation", "<abbr title=\"Personal best\">PB</abbr>", ""},
		{"HTML", "Subscript", "H<sub>2</sub>O", ""},
		{"HTML", "Superscript", "2<sup>nd</sup>", ""},
		{"HTML", "Line break", "Run<br>Jump", ""},
		{"HTML", "Bold", "<strong>Go</strong> or <b>Go</b>", ""},
		{"HTML", "Italic", "<em>Run</em> or <i>Run</i>", ""},
		{"HTML", "Strikethrough", "<del>Old</del> or <s>Old</s>", ""},
		{"HTML", "Code", "<code>+use</code>", ""},
		{"HTML", "Heading link", "<a href=\"#ridge\">Ridge</a>", ""},
		{"HTML", "Collapsible note", "<details>\n<summary>Missed?</summary>\n\nTake the **ladder**.\n\n</details>", ""},
	}
	for i := range examples {
		doc, err := render("", []byte(examples[i].Syntax), nil)
		if err != nil {
			return nil, err
		}
		examples[i].HTML = doc.HTML
	}
	return examples, nil
}
