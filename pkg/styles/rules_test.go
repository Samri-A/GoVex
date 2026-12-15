package styles

import (
	"strings"
	"testing"
)

func TestExtendedStyleFieldsAndStates(t *testing.T) {
	s := Style{
		AlignSelf:      "flex-start",
		JustifySelf:    "center",
		ObjectFit:      "cover",
		AspectRatio:    "16 / 9",
		TextDecoration: "none",
		WhiteSpace:     "nowrap",
		TextOverflow:   "ellipsis",
		OverflowWrap:   "anywhere",
		Outline:        "none",
		Resize:         "vertical",
		Appearance:     "none",
		AccentColor:    "#0057ff",
		FocusVisible:   &Style{Outline: "3px solid var(--ink)"},
		Disabled:       &Style{Opacity: ".55", Cursor: "not-allowed"},
		Rules: map[string]*Style{
			"::after": {Bg: "currentColor", Height: "3px"},
			" > p":    {Margin: "0"},
			"{bad}":   {Color: "red"},
			"</style": {Color: "red"},
		},
	}

	inline := s.CSS()
	for _, want := range []string{
		"align-self:flex-start;",
		"justify-self:center;",
		"object-fit:cover;",
		"aspect-ratio:16 / 9;",
		"text-decoration:none;",
		"white-space:nowrap;",
		"text-overflow:ellipsis;",
		"overflow-wrap:anywhere;",
		"outline:none;",
		"resize:vertical;",
		"appearance:none;",
		"accent-color:#0057ff;",
	} {
		if !strings.Contains(inline, want) {
			t.Errorf("CSS() missing %q in %q", want, inline)
		}
	}

	cls, css := s.CompileClass()
	if cls == "" {
		t.Fatal("expected non-empty compiled class")
	}
	for _, want := range []string{
		"." + cls + ":focus-visible{outline:3px solid var(--ink);}",
		"." + cls + ":disabled{opacity:.55;cursor:not-allowed;}",
		"." + cls + "::after{height:3px;background:currentColor;}",
		"." + cls + " > p{margin:0;}",
	} {
		if !strings.Contains(css, want) {
			t.Errorf("CompileClass() missing %q in:\n%s", want, css)
		}
	}
	if strings.Contains(css, "{bad}") || strings.Contains(css, "</style") {
		t.Fatalf("CompileClass() emitted unsafe selector:\n%s", css)
	}

	merged := s.Merge(Style{
		Disabled: &Style{Opacity: ".4"},
		Rules:    map[string]*Style{" > p": {Color: "blue"}},
	})
	_, mergedCSS := merged.CompileClass()
	if !strings.Contains(mergedCSS, ":disabled{opacity:.4;cursor:not-allowed;}") {
		t.Errorf("expected merged Disabled rule, got:\n%s", mergedCSS)
	}
	if !strings.Contains(mergedCSS, " > p{margin:0;color:blue;}") {
		t.Errorf("expected merged Rules[' > p'], got:\n%s", mergedCSS)
	}
}

func TestNestedRulesAndNewProperties(t *testing.T) {
	s := Style{
		MarginTop: "-20px",
		OverflowX: "auto",
		Md:        &Style{MarginTop: "-56px", Rules: map[string]*Style{" > div": {PaddingLeft: "0"}}},
		Rules: map[string]*Style{
			"::after": {Content: `""`, Height: "5px"},
			" a": {
				Color: "var(--link)",
				Hover: &Style{TextUnderlineOffset: "4px"},
				Dark:  &Style{Color: "#8fb8ff"},
				Lg:    &Style{FontSize: "18px"},
			},
		},
	}

	cls, css := s.CompileClass()
	if cls == "" {
		t.Fatal("expected non-empty compiled class")
	}
	for _, want := range []string{
		"." + cls + "{overflow-x:auto;margin-top:-20px;}",
		"." + cls + "::after{height:5px;content:\"\";}",
		"." + cls + " a{color:var(--link);}",
		"." + cls + " a:hover{text-underline-offset:4px;}",
		"body.dark ." + cls + " a{color:#8fb8ff;}",
		"@media (min-width: 1024px){." + cls + " a{font-size:18px;}}",
		"@media (min-width: 768px){." + cls + "{margin-top:-56px;}}",
		"@media (min-width: 768px){." + cls + " > div{padding-left:0;}}",
	} {
		if !strings.Contains(css, want) {
			t.Errorf("CompileClass() missing %q in:\n%s", want, css)
		}
	}
}
