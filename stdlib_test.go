package holidays_test

import (
	"go/build"
	"strings"
	"testing"
)

// TestCoreUsesStdlibOnly ensures the root holidays package remains framework-free
// and depends only on the Go standard library.
func TestCoreUsesStdlibOnly(t *testing.T) {
	pkg, err := build.ImportDir(".", 0)
	if err != nil {
		t.Fatalf("import root package: %v", err)
	}
	for _, imp := range pkg.Imports {
		if strings.Contains(imp, ".") {
			t.Errorf("root holidays package must not import external package %q", imp)
		}
	}
}
