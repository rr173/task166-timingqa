package smoke

import "testing"

func TestRunCompletesFullWorkflowAndRecovery(t *testing.T) {
	if err := Run(""); err != nil {
		t.Fatalf("Run() error = %v", err)
	}
}
