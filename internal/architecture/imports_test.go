package architecture

import (
	"go/parser"
	"go/token"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestCorePackagesDoNotImportAzureDevOpsAdapter(t *testing.T) {
	for _, directory := range []string{"../metrics", "../report"} {
		files, err := filepath.Glob(filepath.Join(directory, "*.go"))
		if err != nil {
			t.Fatalf("list Go files in %q: %v", directory, err)
		}
		for _, name := range files {
			if strings.HasSuffix(name, "_test.go") {
				continue
			}
			assertNoAzureAdapterImport(t, name)
		}
	}
}

func assertNoAzureAdapterImport(t *testing.T, name string) {
	t.Helper()
	parsed, err := parser.ParseFile(token.NewFileSet(), name, nil, parser.ImportsOnly)
	if err != nil {
		t.Fatalf("parse %q: %v", name, err)
	}
	for _, imported := range parsed.Imports {
		path, err := strconv.Unquote(imported.Path.Value)
		if err != nil {
			t.Fatalf("unquote import in %q: %v", name, err)
		}
		if strings.Contains(path, "/internal/provider/azuredevops") {
			t.Errorf("%s imports Azure DevOps adapter %q", name, path)
		}
	}
}
