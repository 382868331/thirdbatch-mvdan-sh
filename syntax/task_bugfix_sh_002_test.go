package syntax

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixSh002SourceContract(t *testing.T) {
    source, err := os.ReadFile("quote.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "case r == '\\a':") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "case r != '\\a':") {
        t.Fatalf("mutated source contract is still present")
    }
}
