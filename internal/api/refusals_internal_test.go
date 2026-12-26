// SPDX-License-Identifier: BUSL-1.1

package api

import (
	"go/ast"
	"go/parser"
	"go/token"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// inEnglishOnly are the functions with a refusal that no page can word: only a
// program can cause it, or there is no page yet.
var inEnglishOnly = []string{
	"missing",      // an ID the page always sends
	"serveIndex",   // the page itself is missing
	"uiUnreadable", // stops the daemon's start
}

// notWordedYet is how many refusals of a file have no text code yet. A new one
// is made by i18n.Refuse, so a number here only goes down.
var notWordedYet = map[string]int{
	"api/errors.go":            1,
	"api/handlers_adapters.go": 10,
	"api/handlers_capture.go":  2,
	"api/handlers_combined.go": 5,
	"api/handlers_daemon.go":   1,
	"api/handlers_floors.go":   2,
	"api/handlers_update.go":   11,
	"api/survey_service.go":    7,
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
