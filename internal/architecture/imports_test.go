// Package architecture only holds tests: they enforce the rules that the
// compiler cannot, as written in docs/architecture.md and CLAUDE.md.
package architecture

import (
	"fmt"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

const (
	repositoryRoot = "../.."
	modulePrefix   = "github.com/SeeMyPing/placebudget/"
)

func TestEveryImportOfTheRepositoryRespectsTheArchitecture(t *testing.T) {
	imports, err := readImports(repositoryRoot)
	if err != nil {
		t.Fatal(err)
	}
	if len(imports) == 0 {
		t.Fatal("no import was found: the rules check nothing")
	}
	for _, i := range imports {
		if reason := refusal(i.from, i.to); reason != "" {
			t.Errorf("%s: %s cannot import %s: %s", i.file, i.from, i.to, reason)
		}
	}
}

func TestForbiddenImportsAreRefused(t *testing.T) {
	for _, i := range []struct{ from, to string }{
		{"internal/documents", "crypto/aes"},
		{"internal/documents", "crypto/cipher"},
		{"internal/modules/rootkey/file", "crypto/cipher"},
		{"internal/cryptography", "crypto/aes"},
		{"cmd/placebudget", "crypto/aes"},

		{"internal/documents", "internal/modules/storage/local"},
		{"internal/web", "internal/modules/reader/mistral"},
		{"internal/platform/config", "internal/modules/notify/smtp"},
		{"internal/modules/storage", "internal/modules/storage/local"},
		{"internal/modules/reader/mistral", "internal/modules/storage/local"},

		{"internal/alerts", "internal/coverages/queries"},
		{"internal/alerts", "internal/coverages/internal/queries"},
		{"internal/coverage", "internal/coverages/queries"},
		{"cmd/placebudget", "internal/accounts/queries"},
	} {
		if refusal(i.from, i.to) == "" {
			t.Errorf("%s was allowed to import %s", i.from, i.to)
		}
	}
}

func TestAllowedImportsAreAccepted(t *testing.T) {
	for _, i := range []struct{ from, to string }{
		{"internal/crypto", "crypto/aes"},
		{"internal/crypto/stream", "crypto/cipher"},
		{"internal/accounts", "crypto/sha256"},

		{"cmd/placebudget", "internal/modules/storage/local"},
		{"internal/documents", "internal/modules/storage"},
		{"internal/modules/storage/dropbox", "internal/modules/storage"},
		{"internal/modules/storage/dropbox", "internal/modules/storage/oauth"},

		{"internal/alerts", "internal/coverages"},
		{"internal/coverages", "internal/coverages/queries"},
		{"internal/coverages/queries", "internal/platform/database"},
		{"internal/web", "github.com/example/library/internal/queries"},
	} {
		if reason := refusal(i.from, i.to); reason != "" {
			t.Errorf("%s was not allowed to import %s: %s", i.from, i.to, reason)
		}
	}
}

func TestImportsAreReadFromTestsAndFilesExcludedFromTheBuild(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "internal/alerts/alerts_test.go",
		"package alerts_test\n\nimport _ \"crypto/aes\"\n")
	writeFile(t, root, "internal/alerts/alerts_windows.go",
		"//go:build windows\n\npackage alerts\n\nimport _ \""+modulePrefix+"internal/coverages/queries\"\n")
	writeFile(t, root, "internal/alerts/testdata/ignored.go",
		"package ignored\n\nimport _ \"crypto/aes\"\n")

	imports, err := readImports(root)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, i := range imports {
		got = append(got, i.from+" -> "+i.to)
	}
	want := "internal/alerts -> crypto/aes, internal/alerts -> internal/coverages/queries"
	if strings.Join(got, ", ") != want {
		t.Errorf("got %v, want %s", got, want)
	}
}

// refusal explains why a package cannot import another one, or returns an empty
// string. Packages of this repository are given relative to its root.
func refusal(from, to string) string {
	if (to == "crypto/aes" || to == "crypto/cipher") && !isWithin(from, "internal/crypto") {
		return "all encryption goes through internal/crypto"
	}

	parts := strings.Split(to, "/")
	if parts[0] != "internal" || len(parts) < 3 {
		return ""
	}
	switch parts[1] {
	case "platform":
		return ""
	case "modules":
		return refusalOfModule(from, parts)
	default:
		// Queries live in subpackages, so this keeps each table to its domain.
		if domain := path.Join(parts[:2]...); !isWithin(from, domain) {
			return "the subpackages of " + domain + " are private, use its public functions"
		}
		return ""
	}
}

// refusalOfModule lets the packages of a same module share code, such as the
// common test suite, but its interface must not know who implements it.
func refusalOfModule(from string, parts []string) string {
	if len(parts) < 4 || from == "cmd/placebudget" {
		return ""
	}
	module := path.Join(parts[:3]...)
	if from != module && isWithin(from, module) {
		return ""
	}
	return "only cmd/placebudget chooses implementations, use the interface of " + module
}

func isWithin(pkg, parent string) bool {
	return pkg == parent || strings.HasPrefix(pkg, parent+"/")
}

type packageImport struct{ file, from, to string }

// readImports parses the files instead of asking "go list", which leaves out
// those excluded by a build constraint.
func readImports(root string) ([]packageImport, error) {
	var imports []packageImport
	err := fs.WalkDir(os.DirFS(root), ".", func(file string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			if isIgnoredByGo(entry.Name()) {
				return fs.SkipDir
			}
			return nil
		}
		if path.Ext(file) != ".go" {
			return nil
		}
		found, err := readFileImports(root, file)
		imports = append(imports, found...)
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("read imports: %w", err)
	}
	return imports, nil
}

func isIgnoredByGo(directory string) bool {
	return directory == "testdata" || strings.HasPrefix(directory, "_") ||
		(strings.HasPrefix(directory, ".") && directory != ".")
}

func readFileImports(root, file string) ([]packageImport, error) {
	parsed, err := parser.ParseFile(token.NewFileSet(), filepath.Join(root, file), nil, parser.ImportsOnly)
	if err != nil {
		return nil, err
	}
	var imports []packageImport
	for _, spec := range parsed.Imports {
		imported, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			return nil, fmt.Errorf("%s: import %s: %w", file, spec.Path.Value, err)
		}
		imports = append(imports, packageImport{
			file: file,
			from: path.Dir(file),
			to:   strings.TrimPrefix(imported, modulePrefix),
		})
	}
	return imports, nil
}

func writeFile(t *testing.T, root, name, content string) {
	t.Helper()
	file := filepath.Join(root, name)
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}
