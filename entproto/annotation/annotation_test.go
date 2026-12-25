package annotation_test

import (
	"os/exec"
	"strings"
	"testing"
)

// Application binaries link this package through their ent schemas, so it must
// not pull in ent's code generator or the descriptor tooling entproto uses.
func TestDependenciesStayLight(t *testing.T) {
	out, err := exec.Command("go", "list", "-deps", ".").CombinedOutput()
	if err != nil {
		t.Fatalf("go list: %v\n%s", err, out)
	}
	for dep := range strings.Lines(string(out)) {
		dep = strings.TrimSpace(dep)
		for _, banned := range []string{
			"entgo.io/ent/entc",
			"golang.org/x/tools",
		} {
			if dep == banned || strings.HasPrefix(dep, banned+"/") {
				t.Errorf("annotation depends on %s", dep)
			}
		}
	}
}
