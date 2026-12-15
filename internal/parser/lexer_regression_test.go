package parser

import (
	"strings"
	"testing"
)

func TestIssue166LexerEscapesAndComments(t *testing.T) {
	t.Run("quoted string escapes", func(t *testing.T) {
		p := &parser{src: `"a\nb\t\"c\"\\d"`, line: 1}
		got, err := p.readQuotedString()
		if err != nil {
			t.Fatalf("readQuotedString error: %v", err)
		}
		want := "a\nb\t\"c\"\\d"
		if got != want {
			t.Errorf("quoted string escapes: got %q, want %q", got, want)
		}
	})

	cases := []struct {
		name string
		src  string
		want string
	}{
		{"block comment with closer", "a /* ) */ b) rest", "a /* ) */ b"},
		{"line comment with closer", "a // )\n b) rest", "a // )\n b"},
		{"line comment with brace", "x // }\n) rest", "x // }\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := &parser{src: tc.src, line: 1}
			got, err := p.readUntilMatching('(', ')')
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Errorf("delimiter matching: got %q, want %q", got, tc.want)
			}
		})
	}

	if got := splitTopLevel("a /* , */ b, c // ,\n, d", ','); len(got) != 3 {
		t.Errorf("splitTopLevel with comments: got %d parts %q, want 3", len(got), got)
	}
	if got := splitTopLevel(`url string = "http://x", tag string = "/*", n int`, ','); len(got) != 3 {
		t.Errorf("splitTopLevel with comment-like strings: got %d parts %q, want 3", len(got), got)
	}
	if got := splitTopLevel("a int, b int // trailing", ','); len(got) != 2 {
		t.Errorf("splitTopLevel with unterminated line comment: got %d parts %q, want 2", len(got), got)
	}
}

func TestUnterminatedExpressions(t *testing.T) {
	const component = "mod app\ncomponent App() {\n"
	tests := []struct {
		name string
		src  string
		want string
	}{
		{"child", component + "return <p>{\nvalue", "line 4: column 6: unexpected EOF, expected '}'"},
		{"attribute", component + "return <p id={value", "expected '}'"},
		{"parameter", "mod app\ncomponent App(fn func()", "expected ')'"},
		{"style", "mod app\n@style(\n", "line 3: column 1: unexpected EOF, expected ')'"},
		{"JS type", component + "@js[[]string", "expected ']'"},
		{"JS body", component + "@js(alert(1)", "expected ')'"},
		{"child literal", component + `return <p>{"text`, "unterminated literal"},
		{"state literal", component + `state title = "text`, "unterminated literal"},
		{"derived literal", component + "derived label = `text", "unterminated literal"},
		{"flow literal", component + "flow initial = 'a", "unterminated literal"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Parse(tt.src)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("Parse() error = %v, want %q", err, tt.want)
			}
		})
	}
}
