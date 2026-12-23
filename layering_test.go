package engine_test

import (
	"go/parser"
	"go/token"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/gravitton/assert"
)

const module = "github.com/gravitton/engine"

func TestLayering(t *testing.T) {
	imports := importsOf(t)
	for _, from := range slices.Sorted(maps.Keys(imports)) {
		t.Run(module+"/"+from, func(t *testing.T) {
			assert.Contains(t, slices.Collect(maps.Keys(allowed)), groupOf(from), "a package of no group: ")
			for _, to := range imports[from] {
				assert.Contains(t, allowed[groupOf(from)], groupOf(to), to+": ")
			}
		})
	}
}

// importsOf returns the packages of the module, by their path within it, and the packages of the
// module each imports outside its tests, its nested modules and their test data left out.
func importsOf(t *testing.T) map[string][]string {
	t.Helper()
	imports := map[string][]string{}
	err := filepath.WalkDir(".", func(file string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return skipped(file)
		}
		if !strings.HasSuffix(file, ".go") || strings.HasSuffix(file, "_test.go") {
			return nil
		}

		parsed, err := parser.ParseFile(token.NewFileSet(), file, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		from := filepath.ToSlash(filepath.Dir(file))
		for _, spec := range parsed.Imports {
			imported, _ := strconv.Unquote(spec.Path.Value)
			to, ok := strings.CutPrefix(imported, module)
			to = strings.TrimPrefix(to, "/")
			if to == "" {
				to = "."
			}
			if ok && !slices.Contains(imports[from], to) {
				imports[from] = append(imports[from], to)
			}
		}
		if _, ok := imports[from]; !ok {
			imports[from] = nil
		}

		return nil
	})
	assert.NoError(t, err)

	return imports
}

// skipped returns fs.SkipDir for a directory outside the packages of the module: a nested module,
// test data, or one Go ignores.
func skipped(dir string) error {
	if _, err := os.Stat(filepath.Join(dir, "go.mod")); dir != "." && err == nil {
		return fs.SkipDir
	}
	if base := filepath.Base(dir); dir != "." && (base == "testdata" || strings.HasPrefix(base, ".") || strings.HasPrefix(base, "_")) {
		return fs.SkipDir
	}

	return nil
}

// groupOf returns the group of the package, by its path within the module: an internal package by
// its directory, any other by its path.
func groupOf(pkg string) string {
	if strings.HasPrefix(pkg, "internal/") {
		return groups["internal"]
	}
	if found, ok := groups[pkg]; ok {
		return found
	}

	return path.Join("none", pkg)
}

var (
	groups = map[string]string{
		".":                 "engine",
		"internal":          "internal",
		"draw":              "io",
		"input":             "io",
		"audio":             "io",
		"audio/synth":       "layers",
		"snapshot":          "simulation",
		"clock":             "simulation",
		"random":            "simulation",
		"save":              "simulation",
		"animation":         "simulation",
		"driver":            "driver",
		"driver/headless":   "drivers",
		"driver/drivertest": "drivers",
		"scene":             "layers",
		"text":              "layers",
		"atlas":             "layers",
		"enginetest":        "harness",
		"ui":                "layers",
		"debug":             "layers",
	}
	allowed = map[string][]string{
		"io":         {"io"},
		"simulation": {"io", "simulation"},
		"driver":     {"io"},
		"drivers":    {"driver", "io"},
		"internal":   {"io", "simulation", "driver"},
		"engine":     {"io", "simulation", "driver", "internal"},
		"layers":     {"engine", "io", "simulation", "driver", "layers"},
		"harness":    {"engine", "io", "simulation", "driver", "drivers", "layers"},
	}
)
