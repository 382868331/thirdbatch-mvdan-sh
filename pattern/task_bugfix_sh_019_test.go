package pattern

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixSh019SourceContract(t *testing.T) {
    source, err := os.ReadFile("pattern.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "i++") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "i--") {
        t.Fatalf("mutated source contract is still present")
    }
}
