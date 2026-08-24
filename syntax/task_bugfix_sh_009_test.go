package syntax

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixSh009SourceContract(t *testing.T) {
    source, err := os.ReadFile("parser.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "return l&l2 == l") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "return l&l2 != l") {
        t.Fatalf("mutated source contract is still present")
    }
}
