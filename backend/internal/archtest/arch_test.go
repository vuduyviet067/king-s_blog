// Package archtest enforces the dependency rules from CLAUDE.md (section "Dependency rules")
// by inspecting the import graph of every package under internal/.
package archtest

import (
	"errors"
	"go/build"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"
)

const modPath = "github.com/vuduyviet067/king-s_blog/backend"

const modulesPrefix = modPath + "/internal/modules/"

// Imports forbidden in any module's domain/ package.
var domainForbidden = []string{
	"net/http",
	"database/sql",
	"github.com/labstack/echo",
	"github.com/jackc/pgx",
	"github.com/pressly/goose",
	modPath + "/internal/oapi",
	modPath + "/internal/platform/db",
	modPath + "/internal/platform/httpx",
	modPath + "/internal/server",
}

// Imports forbidden in any module's app/ package (use cases talk to ports only).
var appForbidden = []string{
	"net/http",
	"database/sql",
	"github.com/labstack/echo",
	"github.com/jackc/pgx",
	modPath + "/internal/oapi",
	modPath + "/internal/platform/db",
	modPath + "/internal/platform/httpx",
}

type pkg struct {
	path    string
	imports []string
}

func loadPackages(t *testing.T) []pkg {
	t.Helper()
	// go test runs with the package directory (internal/archtest) as cwd.
	root, err := filepath.Abs("..") // backend/internal
	if err != nil {
		t.Fatal(err)
	}
	var pkgs []pkg
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || !d.IsDir() {
			return err
		}
		bp, err := build.ImportDir(path, 0)
		if err != nil {
			var noGo *build.NoGoError
			if errors.As(err, &noGo) {
				return nil
			}
			return err
		}
		rel, _ := filepath.Rel(filepath.Dir(root), path)
		pkgs = append(pkgs, pkg{
			path:    modPath + "/" + filepath.ToSlash(rel),
			imports: bp.Imports, // non-test imports only
		})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(pkgs) == 0 {
		t.Fatal("no packages found")
	}
	return pkgs
}

// moduleOf returns ("blog", "domain/x") for ".../internal/modules/blog/domain/x".
func moduleOf(path string) (module, sub string, ok bool) {
	rest, found := strings.CutPrefix(path, modulesPrefix)
	if !found {
		return "", "", false
	}
	module, sub, _ = strings.Cut(rest, "/")
	return module, sub, true
}

func hasPrefixAny(s string, prefixes []string) (string, bool) {
	for _, p := range prefixes {
		if s == p || strings.HasPrefix(s, p+"/") {
			return p, true
		}
	}
	return "", false
}

func TestModulesOnlyUseOtherModulesPublicPackage(t *testing.T) {
	for _, p := range loadPackages(t) {
		for _, imp := range p.imports {
			impMod, impSub, isModule := moduleOf(imp)
			if !isModule || impSub == "" {
				continue // not a module, or the module's public facade
			}
			ownMod, _, inModule := moduleOf(p.path)
			if inModule && ownMod == impMod {
				continue
			}
			t.Errorf("%s imports %s: other modules may only import %s%s", p.path, imp, modulesPrefix, impMod)
		}
	}
}

func TestDomainHasNoInfrastructureImports(t *testing.T) {
	for _, p := range loadPackages(t) {
		_, sub, ok := moduleOf(p.path)
		if !ok || !inLayer(sub, "domain") {
			continue
		}
		for _, imp := range p.imports {
			if bad, found := hasPrefixAny(imp, domainForbidden); found {
				t.Errorf("%s imports %s (domain must not depend on %s)", p.path, imp, bad)
			}
			if _, impSub, isMod := moduleOf(imp); isMod && (strings.HasPrefix(impSub, "app") || strings.HasPrefix(impSub, "adapters")) {
				t.Errorf("%s imports %s (domain must not depend on app/adapters)", p.path, imp)
			}
		}
	}
}

func TestAppDependsOnlyOnDomainAndPorts(t *testing.T) {
	for _, p := range loadPackages(t) {
		_, sub, ok := moduleOf(p.path)
		if !ok || !inLayer(sub, "app") {
			continue
		}
		for _, imp := range p.imports {
			if bad, found := hasPrefixAny(imp, appForbidden); found {
				t.Errorf("%s imports %s (app must not depend on %s)", p.path, imp, bad)
			}
			if _, impSub, isMod := moduleOf(imp); isMod && strings.HasPrefix(impSub, "adapters") {
				t.Errorf("%s imports %s (app must not depend on adapters)", p.path, imp)
			}
		}
	}
}

func TestPlatformHasNoModuleImports(t *testing.T) {
	for _, p := range loadPackages(t) {
		if !strings.HasPrefix(p.path, modPath+"/internal/platform/") {
			continue
		}
		for _, imp := range p.imports {
			if strings.HasPrefix(imp, modulesPrefix) {
				t.Errorf("%s imports %s (platform must not depend on business modules)", p.path, imp)
			}
		}
	}
}

// inLayer reports whether a module sub-path ("domain", "domain/x") belongs to layer.
func inLayer(sub, layer string) bool {
	return sub == layer || strings.HasPrefix(sub, layer+"/")
}
