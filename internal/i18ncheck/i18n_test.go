package i18ncheck

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
)

const repoRoot = "../.."

var sourceRoots = []string{"cmd", "internal", "pkg"}

// excludedDirs hold non-user-facing packages: the translation loader and its
// tests, test helpers, and this gate itself.
var excludedDirs = map[string]bool{
	"pkg/i18n":           true,
	"pkg/testutil":       true,
	"internal/i18ncheck": true,
}

// identicalTranslations are technical strings that intentionally stay identical
// to their msgid in every locale.
var identicalTranslations = map[string]bool{
	"CPU":               true,
	"DRYCC_CA_CERT: %w": true,
	"ID":                true,
	"SAN":               true,
	"TOKEN":             true,
	"UUID":              true,
}

// untranslatedLiterals are user-visible literals that must not be translated.
var untranslatedLiterals = map[string]bool{
	// Version codename printed by drycc version.
	"canary": true,
	// Git's own error text, matched to detect an existing remote.
	"error: remote %s already exists.": true,
}

var formatVerbRE = regexp.MustCompile(`%[-+#0-9.*\[\]]*[a-zA-Z%]`)
var wordRE = regexp.MustCompile(`[A-Za-z]{2,}|[\x{4e00}-\x{9fff}]`)

func isProse(s string) bool {
	return wordRE.MatchString(formatVerbRE.ReplaceAllString(s, ""))
}

func verbs(s string) []string {
	v := formatVerbRE.FindAllString(s, -1)
	sort.Strings(v)
	return v
}

type poEntry struct {
	msgid    string
	msgstr   string
	obsolete bool
}

func unescapePO(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] != '\\' || i+1 >= len(s) {
			b.WriteByte(s[i])
			continue
		}
		i++
		switch s[i] {
		case 'n':
			b.WriteByte('\n')
		case 't':
			b.WriteByte('\t')
		case 'r':
			b.WriteByte('\r')
		case '"':
			b.WriteByte('"')
		case '\\':
			b.WriteByte('\\')
		case 'x':
			if i+2 < len(s) {
				if v, err := strconv.ParseUint(s[i+1:i+3], 16, 8); err == nil {
					b.WriteByte(byte(v))
					i += 2
					continue
				}
			}
			b.WriteByte('\\')
			b.WriteByte('x')
		default:
			b.WriteByte('\\')
			b.WriteByte(s[i])
		}
	}
	return b.String()
}

func quotedValue(line string) string {
	start := strings.Index(line, `"`)
	end := strings.LastIndex(line, `"`)
	if start < 0 || end <= start {
		return ""
	}
	return line[start+1 : end]
}

func parsePO(t *testing.T, path string) []poEntry {
	t.Helper()

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}

	var entries []poEntry
	var cur *poEntry
	last := ""
	flush := func() {
		if cur != nil && cur.msgid != "" {
			entries = append(entries, *cur)
		}
		cur = nil
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimRight(line, "\r")
		if strings.TrimSpace(line) == "" {
			flush()
			last = ""
			continue
		}
		if cur == nil {
			cur = &poEntry{}
		}
		if strings.HasPrefix(line, "#~") {
			cur.obsolete = true
			continue
		}
		if strings.HasPrefix(line, "#") {
			continue
		}
		switch {
		case strings.HasPrefix(line, "msgid "):
			cur.msgid += quotedValue(line)
			last = "msgid"
		case strings.HasPrefix(line, "msgstr "):
			cur.msgstr += quotedValue(line)
			last = "msgstr"
		case strings.HasPrefix(line, `"`):
			switch last {
			case "msgid":
				cur.msgid += quotedValue(line)
			case "msgstr":
				cur.msgstr += quotedValue(line)
			}
		}
		if last == "" {
			last = "msgstr"
		}
	}
	flush()

	for i := range entries {
		entries[i].msgid = unescapePO(entries[i].msgid)
		entries[i].msgstr = unescapePO(entries[i].msgstr)
	}
	return entries
}

func TestCatalogCoverage(t *testing.T) {
	t.Parallel()

	template := parsePO(t, filepath.Join(repoRoot, "pkg/i18n/translations/drycc/template.pot"))
	templateIDs := make(map[string]bool, len(template))
	for _, e := range template {
		if !e.obsolete {
			templateIDs[e.msgid] = true
		}
	}

	zh := parsePO(t, filepath.Join(repoRoot, "pkg/i18n/translations/drycc/zh_CN/LC_MESSAGES/cli.po"))
	for _, e := range zh {
		if e.obsolete {
			continue
		}
		if !templateIDs[e.msgid] {
			t.Errorf("zh_CN has stale entry not present in template.pot: %q", e.msgid)
		}
		if e.msgstr == "" {
			t.Errorf("zh_CN translation is empty for %q", e.msgid)
			continue
		}
		if e.msgstr == e.msgid && !identicalTranslations[e.msgid] {
			t.Errorf("zh_CN translation equals the English msgid for %q", e.msgid)
		}
		if got, want := verbs(e.msgstr), verbs(e.msgid); !equalStrings(got, want) {
			t.Errorf("zh_CN format verbs mismatch for %q: msgid %v, msgstr %v", e.msgid, want, got)
		}
	}

	en := parsePO(t, filepath.Join(repoRoot, "pkg/i18n/translations/drycc/en_US/LC_MESSAGES/cli.po"))
	for _, e := range en {
		if e.obsolete {
			continue
		}
		if e.msgstr != e.msgid {
			t.Errorf("en_US must mirror msgid, got %q -> %q", e.msgid, e.msgstr)
		}
	}
}

func TestEveryI18nCallSiteIsExtracted(t *testing.T) {
	t.Parallel()

	template := parsePO(t, filepath.Join(repoRoot, "pkg/i18n/translations/drycc/template.pot"))
	templateIDs := make(map[string]bool, len(template))
	for _, e := range template {
		if !e.obsolete {
			templateIDs[e.msgid] = true
		}
	}

	forEachGoFile(t, func(path string, f *ast.File) {
		ast.Inspect(f, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			id, ok := sel.X.(*ast.Ident)
			if !ok || id.Name != "i18n" || (sel.Sel.Name != "T" && sel.Sel.Name != "Errorf") {
				return true
			}
			if len(call.Args) == 0 {
				t.Errorf("%s: i18n.%s called without arguments", path, sel.Sel.Name)
				return true
			}
			lit, ok := call.Args[0].(*ast.BasicLit)
			if !ok || lit.Kind != token.STRING {
				t.Errorf("%s: i18n.%s argument must be a string literal so it can be extracted for translation", path, sel.Sel.Name)
				return true
			}
			s, err := strconv.Unquote(lit.Value)
			if err != nil {
				t.Errorf("%s: cannot parse i18n literal: %v", path, err)
				return true
			}
			if !templateIDs[s] {
				t.Errorf("%s: i18n string is missing from template.pot (run scripts/update-translations.sh -xkg): %q", path, s)
			}
			return true
		})
	})
}

func TestUserVisibleStringsAreWrapped(t *testing.T) {
	t.Parallel()

	check := func(path string, expr ast.Expr, kind string) {
		if expr == nil {
			return
		}
		if containsI18n(expr) {
			return
		}
		lit, ok := expr.(*ast.BasicLit)
		if !ok || lit.Kind != token.STRING {
			return
		}
		s, err := strconv.Unquote(lit.Value)
		if err != nil || !isProse(s) || untranslatedLiterals[s] {
			return
		}
		t.Errorf("%s: unwrapped %s string: %q", path, kind, s)
	}

	forEachGoFile(t, func(path string, f *ast.File) {
		ast.Inspect(f, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.CallExpr:
				sel, ok := x.Fun.(*ast.SelectorExpr)
				if !ok {
					return true
				}
				name := sel.Sel.Name
				recv := ""
				if id, ok := sel.X.(*ast.Ident); ok {
					recv = id.Name
				}
				switch {
				case recv == "fmt" && name == "Errorf":
					check(path, argAt(x, 0), "fmt.Errorf")
				case recv == "errors" && name == "New":
					check(path, argAt(x, 0), "errors.New")
				case recv == "fmt" && name == "Fprintf":
					check(path, argAt(x, 1), "fmt.Fprintf")
				case recv == "fmt" && (name == "Print" || name == "Println" || name == "Printf" || name == "Fprint" || name == "Fprintln"):
					idx := 0
					if name == "Fprint" || name == "Fprintln" {
						idx = 1
					}
					check(path, argAt(x, idx), "fmt."+name)
				case recv == "d" && (name == "Print" || name == "Println" || name == "Printf" || name == "PrintErr" || name == "PrintErrln" || name == "PrintErrf"):
					check(path, argAt(x, 0), "DryccCmd."+name)
				case name == "getDefaultFormatTable":
					if cl, ok := argAt(x, 0).(*ast.CompositeLit); ok {
						for _, elt := range cl.Elts {
							check(path, elt, "table header")
						}
					}
				case name == "Append":
					if cl, ok := argAt(x, 0).(*ast.CompositeLit); ok {
						for _, elt := range cl.Elts {
							check(path, elt, "table cell")
						}
					}
				case strings.HasSuffix(name, "Var") || strings.HasSuffix(name, "VarP") || strings.HasSuffix(name, "VarE"):
					if len(x.Args) >= 3 {
						check(path, x.Args[len(x.Args)-1], "flag description")
					}
				}
			case *ast.CompositeLit:
				typ := ""
				switch tt := x.Type.(type) {
				case *ast.Ident:
					typ = tt.Name
				case *ast.SelectorExpr:
					typ = tt.Sel.Name
				}
				if typ != "Command" {
					return true
				}
				for _, elt := range x.Elts {
					kv, ok := elt.(*ast.KeyValueExpr)
					if !ok {
						continue
					}
					key, ok := kv.Key.(*ast.Ident)
					if !ok {
						continue
					}
					if key.Name == "Short" || key.Name == "Long" {
						check(path, kv.Value, "cobra."+key.Name)
					}
				}
			}
			return true
		})
	})
}

func argAt(call *ast.CallExpr, index int) ast.Expr {
	if len(call.Args) <= index {
		return nil
	}
	return call.Args[index]
}

func containsI18n(expr ast.Expr) bool {
	found := false
	ast.Inspect(expr, func(n ast.Node) bool {
		if found {
			return false
		}
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		id, ok := sel.X.(*ast.Ident)
		if ok && id.Name == "i18n" {
			found = true
			return false
		}
		return true
	})
	return found
}

func forEachGoFile(t *testing.T, fn func(path string, f *ast.File)) {
	t.Helper()

	fset := token.NewFileSet()
	for _, dir := range sourceRoots {
		root := filepath.Join(repoRoot, dir)
		err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
			if err != nil {
				return err
			}
			rel, err := filepath.Rel(repoRoot, path)
			if err != nil {
				return err
			}
			if info.IsDir() {
				if excludedDirs[rel] {
					return filepath.SkipDir
				}
				return nil
			}
			if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return nil
			}
			f, err := parser.ParseFile(fset, path, nil, 0)
			if err != nil {
				return fmt.Errorf("parse %s: %w", path, err)
			}
			fn(rel, f)
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
