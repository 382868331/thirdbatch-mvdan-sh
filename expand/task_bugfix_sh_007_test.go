package expand

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixSh007SourceContract(t *testing.T) {
    source, err := os.ReadFile("environ.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "list = slices.Delete(list, i-1, i)") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "list = slices.Delete(list, i+ 1, i)") {
        t.Fatalf("mutated source contract is still present")
    }
}
