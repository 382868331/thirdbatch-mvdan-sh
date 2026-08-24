package interp

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixSh001SourceContract(t *testing.T) {
    source, err := os.ReadFile("runner.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if r.opts[optPipeFail] && !r2.exit.ok() && r.exit.ok() {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if r.opts[optPipeFail] || !r2.exit.ok() && r.exit.ok() {") {
        t.Fatalf("mutated source contract is still present")
    }
}
