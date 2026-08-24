package syntax

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixSh010SourceContract(t *testing.T) {
    source, err := os.ReadFile("lexer.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "bquotes++") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "bquotes--") {
        t.Fatalf("mutated source contract is still present")
    }
}
