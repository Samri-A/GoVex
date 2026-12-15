package modfile

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseAndResolve(t *testing.T) {
	src := `
// _mod.gox
map {
    root       -> "./core/App.gox"
    ui         -> "./core/components/"
    services   -> "./core/services/"
    css        -> "./core/styles/"
}
`
	mf, err := Parse(src)
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}
	mf.RootDir = "/project"

	if len(mf.Aliases) != 4 {
		t.Fatalf("expected 4 aliases, got %d", len(mf.Aliases))
	}

	tests := []struct {
		in   string
		want string
	}{
		{"root", filepath.Join("/project", "core/App.gox")},
		{"ui", filepath.Join("/project", "core/components")},
		{"ui/forms", filepath.Join("/project", "core/components/forms")},
		{"services", filepath.Join("/project", "core/services")},
		{"./local/foo.gox", filepath.Join("/project", "local/foo.gox")},
	}

	for _, tc := range tests {
		got, err := mf.Resolve(tc.in)
		if err != nil {
			t.Errorf("Resolve(%q) unexpected error: %v", tc.in, err)
			continue
		}
		if got != tc.want {
			t.Errorf("Resolve(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}

	if _, err := mf.Resolve("unknown/pkg"); err == nil {
		t.Errorf("expected error for unknown alias")
	}
}

func TestKeyValidationCodes(t *testing.T) {
	cases := []struct {
		name    string
		src     string
		wantErr string
	}{
		{name: "reserved gox key", src: `map { styles -> "./s/" }`, wantErr: "E010"},
		{name: "reserved stdlib key", src: `map { strings -> "./s/" }`, wantErr: "E011"},
		{name: "uppercase key", src: `map { Ui -> "./ui/" }`, wantErr: "E012"},
		{name: "duplicate key", src: "map {\n ui -> \"./a/\"\n ui -> \"./b/\"\n}", wantErr: "E013"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Parse(tc.src)
			if err == nil {
				t.Fatalf("expected error containing %s, got nil", tc.wantErr)
			}
			if !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("error = %q, want code %s", err.Error(), tc.wantErr)
			}
		})
	}
}

func TestPathValidationCodes(t *testing.T) {
	dir := t.TempDir()
	_ = os.MkdirAll(filepath.Join(dir, "core", "styles"), 0o755)

	src := `map {
    root     -> "./core/Main.gox"
    services -> "../../other/"
    ui       -> "/etc/"
    css      -> "./core/styles/"
    theme    -> "./core/styles/"
}`
	mf, err := Parse(src)
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}
	mf.RootDir = dir
	diags := mf.ValidatePaths()

	for _, code := range []string{"E020", "E021", "W022"} {
		if !diags.ContainsCode(code) {
			t.Errorf("expected diagnostic %s, got:\n%s", code, diags.Error())
		}
	}
}

func TestParseErrors(t *testing.T) {
	cases := []string{
		`invalid { a -> "./a" }`,
		`map { a "./a" }`,
		`map { a -> "./a"`,
	}
	for _, src := range cases {
		if _, err := Parse(src); err == nil {
			t.Errorf("expected parse error for %q, got nil", src)
		}
	}
}

func TestLoadDoesNotFallBackOnNonNotExistError(t *testing.T) {
	dir := t.TempDir()
	// A directory named _mod.gox fails to read with a non-ENOENT error (EISDIR).
	if err := os.Mkdir(filepath.Join(dir, FileName), 0o755); err != nil {
		t.Fatal(err)
	}

	_, err := Load(dir)
	if err == nil {
		t.Fatal("Load error = nil, want read error for _mod.gox")
	}
	if strings.Contains(err.Error(), AltFileName) {
		t.Fatalf("Load error = %v, want the _mod.gox read error, not a fallback to %s", err, AltFileName)
	}
	if !strings.Contains(err.Error(), filepath.Join(dir, FileName)) {
		t.Fatalf("Load error = %v, want it to name %s", err, filepath.Join(dir, FileName))
	}
}

func TestValidatePathsWarnsOnOverlappingAliases(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "core", "pages"), 0o755); err != nil {
		t.Fatal(err)
	}
	src := "map {\n\tpages -> \"./core/pages/\"\n\tcss -> \"./core/\"\n}\n"
	mf, err := ParseWithName(FileName, src)
	if err != nil {
		t.Fatalf("unexpected parse errors: %v", err)
	}
	mf.RootDir = dir
	pathDiags := mf.ValidatePaths()
	if len(pathDiags) != 1 || pathDiags.HasErrors() || pathDiags[0].Code != "W023" {
		t.Fatalf("expected single W023 warning, got %+v", pathDiags)
	}
}

func TestResolveSubdirAllowedUnlessConfiguredModule(t *testing.T) {
	mf, err := ParseWithName(FileName, "map {\n\ttheme -> \"./core/theme/\"\n\tpages -> \"./core/pages/\"\n\tnested -> \"./core/theme/css/\"\n}\n")
	if err != nil {
		t.Fatalf("unexpected parse errors: %v", err)
	}
	mf.RootDir = "/proj"

	got, err := mf.Resolve("theme/icons")
	if err != nil {
		t.Fatalf("expected non-module subdir theme/icons to resolve, got %v", err)
	}
	if got != filepath.Join("/proj", "core", "theme", "icons") {
		t.Fatalf("got %q", got)
	}

	if _, err := mf.Resolve("theme/css"); err == nil || !strings.Contains(err.Error(), `module "nested"`) {
		t.Fatalf("expected subdir targeting configured module to fail, got %v", err)
	}
	if _, err := mf.Resolve("theme/../pages"); err == nil {
		t.Fatalf("expected parent traversal out of alias to fail")
	}
}

func TestParseRejectsUnterminatedBlockComment(t *testing.T) {
	for _, src := range []string{
		"/* only a comment",
		"map {}\n  /* trailing comment",
		"map { /* inside map",
	} {
		_, err := Parse(src)
		if err == nil || !strings.Contains(err.Error(), "unterminated block comment") {
			t.Errorf("Parse(%q) error = %v, want unterminated block comment", src, err)
		}
	}
	if _, err := Parse("/* leading */ map {} /* trailing */"); err != nil {
		t.Errorf("Parse with terminated comments: %v", err)
	}
}
