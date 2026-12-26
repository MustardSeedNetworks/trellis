// SPDX-License-Identifier: BUSL-1.1

package i18n_test

import (
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"maps"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/MustardSeedNetworks/roots/pkg/apierr"

	"github.com/MustardSeedNetworks/trellis/internal/i18n"
)

func refusalTexts(t *testing.T, lang string) map[string]i18n.Text {
	t.Helper()
	data, err := os.ReadFile("locales/" + lang + "/refusals.json")
	if err != nil {
		t.Fatal(err)
	}
	var texts map[string]i18n.Text
	if err = json.Unmarshal(data, &texts); err != nil {
		t.Fatal(err)
	}
	return texts
}

func declaredCodes(t *testing.T) []string {
	t.Helper()
	file, err := parser.ParseFile(token.NewFileSet(), "refusals.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	var codes []string
	ast.Inspect(file, func(node ast.Node) bool {
		spec, ok := node.(*ast.ValueSpec)
		if !ok {
			return true
		}
		if typ, isRefusal := spec.Type.(*ast.Ident); !isRefusal || typ.Name != "Refusal" {
			return true
		}
		code, unquoteErr := strconv.Unquote(spec.Values[0].(*ast.BasicLit).Value)
		if unquoteErr != nil {
			t.Fatal(unquoteErr)
		}
		codes = append(codes, code)
		return true
	})
	slices.Sort(codes)
	return codes
}

func placeholders(text i18n.Text) []string {
	return slices.Compact(slices.Sorted(slices.Values(
		regexp.MustCompile(`\{\{\w+\}\}`).FindAllString(text.Message+text.Hint, -1))))
}

// A refusal has a message and a hint in each language, and they name the same values.
func TestEveryRefusalHasItsTexts(t *testing.T) {
	t.Parallel()
	codes := declaredCodes(t)
	english := refusalTexts(t, "en")
	for _, lang := range []string{"en", "es"} {
		texts := refusalTexts(t, lang)
		if known := slices.Sorted(maps.Keys(texts)); !slices.Equal(known, codes) {
			t.Errorf("%s has texts for\n%q, want\n%q", lang, known, codes)
		}
		for code, text := range texts {
			// The hint of a fault ends with the ID to look for.
			if !strings.HasSuffix(text.Message, ".") || !strings.HasSuffix(text.Hint, ".") && code != "internal_fault" {
				t.Errorf("%s: %s lacks a message or a hint that ends with a full stop: %+v", lang, code, text)
			}
			if got, want := placeholders(text), placeholders(english[code]); !slices.Equal(got, want) {
				t.Errorf("%s: the texts of %s name %q, and in English %q", lang, code, got, want)
			}
		}
	}
}

func TestRefuseSendsTheTextAndItsCode(t *testing.T) {
	t.Parallel()
	refused := i18n.Refuse(apierr.InvalidInput, i18n.RefusedTxPowerRange, apierr.Values{"min": -10, "max": 36})
	if want := "Enter a transmit power between -10 and 36 dBm."; refused.Hint != want {
		t.Errorf("hint = %q, want %q", refused.Hint, want)
	}
	if refused.Text == nil || refused.Text.Code != "tx_power_range" || refused.Text.Values["max"] != 36 {
		t.Errorf("text = %+v, want the code with its values", refused.Text)
	}
}
