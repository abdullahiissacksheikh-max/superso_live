package supervisorproof

import "testing"

func TestBrokerStageEnvironmentScope(t *testing.T) {
	if !stageEnvironment("production", "production") || stageEnvironment("staging", "production") || !stageEnvironment("staging", "development") {
		t.Fatal("stage environment scope")
	}
}
