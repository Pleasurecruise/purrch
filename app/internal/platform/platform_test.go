package platform

import (
	"errors"
	"fmt"
	"runtime"
	"testing"

	"github.com/Pleasurecruise/purrch/app/internal/inputhook"
)

func TestInputProblem(t *testing.T) {
	if got := InputProblem(errors.New("boom")); got != NoFix {
		t.Errorf("unrelated error needs fix %d", got)
	}
	want := InputMonitoring
	if runtime.GOOS == "linux" {
		want = InputGroup
	}
	if got := InputProblem(fmt.Errorf("listen: %w", inputhook.ErrPermission)); got != want {
		t.Errorf("permission error on %s needs fix %d, want %d", runtime.GOOS, got, want)
	}
}
