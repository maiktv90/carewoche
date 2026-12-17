package scan

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestEngineHasNoNetworkAccessAndRunsCommandsOnlyThroughRunner(t *testing.T) {
	moduleRoot := filepath.Join("..", "..")
	err := filepath.WalkDir(moduleRoot, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		inSystem := filepath.Dir(path) == filepath.Join(moduleRoot, "internal", "system")
		for _, spec := range file.Imports {
			imported, _ := strconv.Unquote(spec.Path.Value)
			if imported == "net" || strings.HasPrefix(imported, "net/") || imported == "crypto/tls" {
				t.Errorf("%s imports %s: the engine must not touch the network", path, imported)
			}
			if imported == "os/exec" && !inSystem {
				t.Errorf("%s imports os/exec: run commands through system.Runner", path)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
