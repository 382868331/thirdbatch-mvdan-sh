package interp

import (
    "os"
    "strings"
    "testing"
)

func TestTaskDiagnosisSh020SourceContract(t *testing.T) {
    source, err := os.ReadFile("api.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if _, ok := node.(*syntax.File); ok || r.exit.exiting {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if _, ok := node.(*syntax.File); ok && r.exit.exiting {") {
        t.Fatalf("mutated source contract is still present")
    }
}
