package supervisorproof

import "testing"

func TestBrokerStageEnvironmentScope(t *testing.T) {
	if !StageEnvironment("production", "production") || StageEnvironment("staging", "production") || !StageEnvironment("staging", "development") {
		t.Fatal("stage environment scope")
	}
}
