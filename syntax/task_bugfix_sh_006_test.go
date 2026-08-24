package syntax

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixSh006SourceContract(t *testing.T) {
    source, err := os.ReadFile("parser.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if p.tok != _EOF {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if p.tok == _EOF {") {
        t.Fatalf("mutated source contract is still present")
    }
}
