package interp

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixSh003SourceContract(t *testing.T) {
    source, err := os.ReadFile("trace.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if err := t.printer.Print(&t.buf, x); err != nil {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if err := t.printer.Print(&t.buf, x); err == nil {") {
        t.Fatalf("mutated source contract is still present")
    }
}
