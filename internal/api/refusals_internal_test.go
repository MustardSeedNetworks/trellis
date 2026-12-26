// SPDX-License-Identifier: BUSL-1.1

package api

import (
	"encoding/json"
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/MustardSeedNetworks/roots/pkg/apierr"
	"github.com/MustardSeedNetworks/roots/pkg/apierr/classify"

	"github.com/MustardSeedNetworks/trellis/internal/i18n"
)

// inEnglishOnly are the functions with a refusal that no page can word: only a
// program can cause it, or there is no page yet.
var inEnglishOnly = []string{
	"GenerateReport", // the page names only languages a report has
	"SetUpdateMode",  // the page offers only the modes there are
	"adapterChoice",  // the page offers only the modes there are
	"missing",        // an ID the page always sends
	"oneSubject",     // the page asks about one of the two
	"serveIndex",     // the page itself is missing
	"uiUnreadable",   // stops the daemon's start
}

// notWordedYet is how many refusals of a file have no text code yet. A new one
// is made by i18n.Refuse, so a number here only goes down.
var notWordedYet = map[string]int{
	"api/errors.go":            1,
	"api/handlers_floors.go":   1,
	"api/survey_service.go":    6,
	"auth/gate.go":             1,
	"auth/interceptor.go":      2,
	"auth/passkey.go":          7,
	"auth/password.go":         3,
	"auth/recovery_passkey.go": 2,
	"auth/stepup.go":           3,
	"auth/totp.go":             7,
	"auth/wire.go":             18,
}

// makesBareRefusal says whether call makes a refusal without a text code.
func makesBareRefusal(call *ast.CallExpr) bool {
	fn, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	pkg, ok := fn.X.(*ast.Ident)
	if !ok {
		return false
	}
	return pkg.Name == "apierr" && slices.Contains([]string{"New", "Wrap", "Invalid"}, fn.Sel.Name) ||
		pkg.Name == "setupcode" && fn.Sel.Name == "Unavailable" // roots' own words
}

// A refusal that a person at the page can meet is made by i18n.Refuse, so that
// the page can word it in its own language.
func TestRefusalsHaveATextCode(t *testing.T) {
	t.Parallel()
	files, err := filepath.Glob("../*/*.go")
	if err != nil {
		t.Fatal(err)
	}
	bare := map[string]int{}
	var english []string
	for _, path := range files {
		name := strings.TrimPrefix(filepath.ToSlash(path), "../")
		if strings.HasSuffix(name, "_test.go") || strings.HasPrefix(name, "i18n/") {
			continue
		}
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, decl := range file.Decls {
			fn, isFunc := decl.(*ast.FuncDecl)
			ast.Inspect(decl, func(node ast.Node) bool {
				call, ok := node.(*ast.CallExpr)
				if !ok || !makesBareRefusal(call) {
					return true
				}
				if isFunc && strings.HasPrefix(name, "api/") && slices.Contains(inEnglishOnly, fn.Name.Name) {
					english = append(english, fn.Name.Name)
				} else {
					bare[name]++
				}
				return true
			})
		}
	}
	if !maps.Equal(bare, notWordedYet) {
		t.Errorf("refusals without a text code:\n%v, want\n%v\nMake a refusal with i18n.Refuse, "+
			"or name its function in inEnglishOnly if only a program can cause it.", bare, notWordedYet)
	}
	slices.Sort(english)
	if english = slices.Compact(english); !slices.Equal(english, inEnglishOnly) {
		t.Errorf("functions that refuse in English only: %q, want %q", english, inEnglishOnly)
	}
}

// A refusal that is made with its values on the spot gives the ones its text names.
func TestRefusalsCarryTheirValues(t *testing.T) {
	t.Parallel()
	data, err := os.ReadFile("../i18n/locales/en/refusals.json")
	if err != nil {
		t.Fatal(err)
	}
	var texts map[string]i18n.Text
	if err = json.Unmarshal(data, &texts); err != nil {
		t.Fatal(err)
	}
	codes := refusalCodes(t)
	files, err := filepath.Glob("../*/*.go")
	if err != nil {
		t.Fatal(err)
	}
	checked := 0
	for _, path := range files {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(file, func(node ast.Node) bool {
			call, ok := node.(*ast.CallExpr)
			if !ok || len(call.Args) != 3 || !selects(call.Fun, "i18n", "Refuse") {
				return true
			}
			why, ok := call.Args[1].(*ast.SelectorExpr)
			if !ok {
				return true // chosen elsewhere
			}
			given, ok := literalKeys(t, call.Args[2])
			if !ok {
				return true
			}
			checked++
			text := texts[codes[why.Sel.Name]]
			var named []string
			for _, match := range regexp.MustCompile(`\{\{(\w+)\}\}`).FindAllStringSubmatch(text.Message+text.Hint, -1) {
				named = append(named, match[1])
			}
			slices.Sort(named)
			if named = slices.Compact(named); !slices.Equal(given, named) {
				t.Errorf("%s: %s gets the values %q, and its text names %q", path, why.Sel.Name, given, named)
			}
			return true
		})
	}
	if checked == 0 {
		t.Error("no refusal found")
	}
}

func selects(expr ast.Expr, pkg, name string) bool {
	fn, ok := expr.(*ast.SelectorExpr)
	if !ok || fn.Sel.Name != name {
		return false
	}
	from, ok := fn.X.(*ast.Ident)
	return ok && from.Name == pkg
}

// literalKeys are the sorted keys of a literal map, none for nil, and not ok for
// anything else.
func literalKeys(t *testing.T, values ast.Expr) ([]string, bool) {
	t.Helper()
	if name, ok := values.(*ast.Ident); ok && name.Name == "nil" {
		return nil, true
	}
	literal, ok := values.(*ast.CompositeLit)
	if !ok {
		return nil, false
	}
	var keys []string
	for _, element := range literal.Elts {
		key, err := strconv.Unquote(element.(*ast.KeyValueExpr).Key.(*ast.BasicLit).Value)
		if err != nil {
			t.Fatal(err)
		}
		keys = append(keys, key)
	}
	slices.Sort(keys)
	return keys, true
}

// refusalCodes are the codes of i18n by the name of their constant.
func refusalCodes(t *testing.T) map[string]string {
	t.Helper()
	file, err := parser.ParseFile(token.NewFileSet(), "../i18n/refusals.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	codes := map[string]string{}
	ast.Inspect(file, func(node ast.Node) bool {
		spec, ok := node.(*ast.ValueSpec)
		if !ok || !strings.HasPrefix(spec.Names[0].Name, "Refused") {
			return true
		}
		code, unquoteErr := strconv.Unquote(spec.Values[0].(*ast.BasicLit).Value)
		if unquoteErr != nil {
			t.Fatal(unquoteErr)
		}
		codes[spec.Names[0].Name] = code
		return true
	})
	return codes
}

// osCausesLeftOut are the causes roots knows that osCause has no text for: the
// caller's own text says more.
var osCausesLeftOut = []string{
	classify.TextAddressInUse,       // a busy radio reads as one; the daemon opens no other address
	classify.TextNoCapturePrivilege, // a scan has capture.ErrPermission; here it is a file without a path
	classify.TextNoRoute,            // to the iperf3 server: throughputError
	classify.TextConnectionRefused,  // by the iperf3 server: throughputError
	classify.TextTimeout,            // of the iperf3 server: throughputError; of a scan: radioFailed
}

// A cause roots adds needs a text, or a reason to have none.
func TestOSCausesHaveTheirTexts(t *testing.T) {
	t.Parallel()
	for _, code := range classify.TextCodes() {
		for _, goos := range []string{"linux", "darwin", "windows"} {
			why, given, ok := osRefusal(apierr.Text{Code: code, Values: apierr.Values{"os": goos, "path": "/data/trellis.db"}})
			if ok == slices.Contains(osCausesLeftOut, code) {
				t.Errorf("%s: has a text = %v; give it one, or name it in osCausesLeftOut", code, ok)
			}
			if !ok {
				continue
			}
			text, err := why.Text(given)
			if err != nil || strings.Contains(text.Message+text.Hint, "{{") {
				t.Errorf("%s on %s: %+v, %v", code, goos, text, err)
			}
		}
	}
	why, given, _ := osRefusal(apierr.Text{Code: classify.TextReadOnly, Values: apierr.Values{"os": "linux"}})
	if why != i18n.RefusedOSReadOnlyUnnamed || given != nil {
		t.Errorf("a read-only place without a path = %s with %v", why, given)
	}
}

// What a scan meets is not told as an address in use or a silent peer.
func TestAScanKeepsItsOwnWords(t *testing.T) {
	t.Parallel()
	for text, want := range map[string]i18n.Refusal{
		"trigger scan: device or resource busy": i18n.RefusedRadioFailed,
		"trigger scan: i/o timeout":             i18n.RefusedRadioFailed,
		"trigger scan: no such device":          i18n.RefusedAdapterMissing,
	} {
		e, ok := apierr.As(orElse(errors.New(text), radioFailed))
		if !ok || e.Text == nil || e.Text.Code != string(want) {
			t.Errorf("%q = %+v, want %s", text, e, want)
		}
	}
}

// An error of the operating system keeps its class and the cause for the log.
func TestOSCauseIsWordedByItsCode(t *testing.T) {
	t.Parallel()
	denied := &fs.PathError{Op: "open", Path: "/data/trellis.db", Err: fs.ErrPermission}
	e, ok := apierr.As(toAPIError(denied))
	if !ok || e.Code != apierr.PermissionDenied || e.Text == nil || e.Text.Code != string(i18n.RefusedOSAccessDenied) {
		t.Fatalf("toAPIError = %+v, want a denied path with its text code", e)
	}
	if !strings.Contains(e.Message, denied.Path) || !errors.Is(e, denied) {
		t.Errorf("message %q does not name the path, or the cause is lost", e.Message)
	}
}

// On a Mac the data folder is under "Application Support", and a command is
// copied as it stands.
func TestCommandsQuoteTheirPath(t *testing.T) {
	t.Parallel()
	const path = "/Users/ana/Library/Application Support/Trellis/approvals"
	quoted := `"` + path + `"`
	for goos, command := range map[string]string{"darwin": "ls -ld ", "linux": "ls -ld ", "windows": "icacls "} {
		why, values, _ := osRefusal(apierr.Text{Code: classify.TextAccessDenied, Values: apierr.Values{"os": goos, "path": path}})
		if text, err := why.Text(values); err != nil || !strings.Contains(text.Hint, "`"+command+quoted+"`") {
			t.Errorf("%s: hint = %q, %v, want %s%s", goos, text.Hint, err, command, quoted)
		}
	}
	for _, lang := range []string{"en", "es"} {
		data, err := os.ReadFile("../i18n/locales/" + lang + "/refusals.json")
		if err != nil {
			t.Fatal(err)
		}
		var texts map[string]i18n.Text
		if err = json.Unmarshal(data, &texts); err != nil {
			t.Fatal(err)
		}
		for code, text := range texts {
			for _, command := range regexp.MustCompile("`[^`]*{{path}}[^`]*`").FindAllString(text.Hint, -1) {
				if !strings.Contains(command, `"{{path}}"`) {
					t.Errorf("%s: %s does not quote the path in %s", lang, code, command)
				}
			}
		}
	}
}
