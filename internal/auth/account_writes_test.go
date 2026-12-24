// SPDX-License-Identifier: BUSL-1.1

package auth_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"io/fs"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// withoutSessionEpoch are the calls that change the administrator's account
// without naming a session, by file, function and write, each with why. The credential store's other writes
// take a session's epoch.
func withoutSessionEpoch() map[string]string {
	return map[string]string{
		"account.go:Claim Claim":                                     "is setup",
		"gate.go:handleRecover ResetPassword":                        "is the recovery",
		"recovery_passkey.go:applyPasskeyRecovery Update":            "is the recovery with a passkey",
		"recovery_passkey.go:handleRecoveryPasskeyFinish UsePasskey": "records the passkey's use",
		"passkey.go:handleLoginPasskeyFinish UsePasskey":             "records a sign-in",
	}
}

// TestAccountWritesCheckTheSession: a new write takes the session's epoch, or is
// listed above with why it does not. It looks at one function at a time, and
// knows the store by the names it has today.
func TestAccountWritesCheckTheSession(t *testing.T) {
	storeWrite := regexp.MustCompile(
		`(^|\.)(s|store|accounts?|cs)\.(Update|Claim|ResetPassword|UsePasskey|ClearSecondFactors)$`)
	listed, found := withoutSessionEpoch(), accountWriters(t, storeWrite)
	for name, at := range found {
		if _, ok := listed[name]; !ok || len(at) > 1 {
			t.Errorf("%s changes the account without a session's epoch at %v", name, at)
		}
	}
	for name := range listed {
		if _, ok := found[name]; !ok {
			t.Errorf("%s is listed and no longer needs to be", name)
		}
	}
}

// accountWriters returns every call of a write that storeWrite matches, by file,
// function and write.
func accountWriters(t *testing.T, storeWrite *regexp.Regexp) map[string][]token.Position {
	t.Helper()
	found := map[string][]token.Position{}
	fset := token.NewFileSet()
	visit := func(path string, _ fs.DirEntry, err error) error {
		if err != nil || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		file, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		for _, decl := range file.Decls {
			name := filepath.Base(path)
			if fn, ok := decl.(*ast.FuncDecl); ok {
				name += ":" + fn.Name.Name
			}
			ast.Inspect(decl, func(n ast.Node) bool {
				if call, ok := n.(*ast.CallExpr); ok {
					if write := storeWrite.FindStringSubmatch(types.ExprString(call.Fun)); write != nil {
						key := name + " " + write[len(write)-1]
						found[key] = append(found[key], fset.Position(call.Pos()))
					}
				}
				return true
			})
		}
		return nil
	}
	for _, dir := range []string{"../../internal", "../../cmd"} {
		if err := filepath.WalkDir(dir, visit); err != nil {
			t.Fatal(err)
		}
	}
	return found
}
