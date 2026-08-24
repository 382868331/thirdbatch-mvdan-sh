package interp

import (
    "os"
    "strings"
    "testing"
)

func TestTaskDiagnosisSh008SourceContract(t *testing.T) {
    source, err := os.ReadFile("builtin.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if g.runeidx+1 < len(opts) {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if g.runeidx+1 <= len(opts) {") {
        t.Fatalf("mutated source contract is still present")
    }
}
