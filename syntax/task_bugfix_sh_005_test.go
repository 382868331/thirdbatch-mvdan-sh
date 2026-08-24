package syntax

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixSh005SourceContract(t *testing.T) {
    source, err := os.ReadFile("walk.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "p.printf(\"<recovered>\")") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "p.printf(\"<=recovered>\")") {
        t.Fatalf("mutated source contract is still present")
    }
}
