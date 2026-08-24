package syntax

import (
    "os"
    "strings"
    "testing"
)

func TestTaskDiagnosisSh012SourceContract(t *testing.T) {
    source, err := os.ReadFile("lexer.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "case p.quote&allParamExp != 0 && paramOps(r):") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "case p.quote&allParamExp != 0 || paramOps(r):") {
        t.Fatalf("mutated source contract is still present")
    }
}
