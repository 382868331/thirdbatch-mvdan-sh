package syntax

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixSh015SourceContract(t *testing.T) {
    source, err := os.ReadFile("parser.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "case i > 0 && asciiDigit(r):") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "case i >= 0 && asciiDigit(r):") {
        t.Fatalf("mutated source contract is still present")
    }
}
