package scan

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestEveryTextHasBothLanguagesWithMatchingPlaceholders(t *testing.T) {
	moduleRoot := filepath.Join("..", "..")
	err := filepath.WalkDir(moduleRoot, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			return err
		}
		ast.Inspect(file, func(node ast.Node) bool {
			literal, ok := node.(*ast.CompositeLit)
			if !ok || !isTextLiteral(literal) {
				return true
			}
			values := map[string]string{}
			for _, element := range literal.Elts {
				pair, ok := element.(*ast.KeyValueExpr)
				if !ok {
					continue
				}
				key, _ := pair.Key.(*ast.Ident)
				value, _ := pair.Value.(*ast.BasicLit)
				if key != nil && value != nil {
					values[key.Name], _ = strconv.Unquote(value.Value)
				}
			}
			position := fset.Position(literal.Pos())
			if values["En"] == "" || values["De"] == "" {
				t.Errorf("%s: text needs both En and De", position)
			} else if verbs(values["En"]) != verbs(values["De"]) {
				t.Errorf("%s: En %q and De %q use different placeholders", position, values["En"], values["De"])
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func isTextLiteral(literal *ast.CompositeLit) bool {
	for _, element := range literal.Elts {
		if pair, ok := element.(*ast.KeyValueExpr); ok {
			if key, ok := pair.Key.(*ast.Ident); ok && key.Name == "En" {
				return true
			}
		}
	}
	return false
}

func verbs(format string) string {
	var found []string
	for i := 0; i < len(format)-1; i++ {
		if format[i] != '%' {
			continue
		}
		j := i + 1
		for j < len(format) && strings.ContainsRune("0123456789.-+ #", rune(format[j])) {
			j++
		}
		if j < len(format) && format[j] != '%' {
			found = append(found, string(format[j]))
		}
		i = j
	}
	return strings.Join(found, "")
}
