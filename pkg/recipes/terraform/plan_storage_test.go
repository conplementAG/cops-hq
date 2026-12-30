package terraform

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_PolicyWithPlanExpiryRuleKeepsOtherRules(t *testing.T) {
	tests := []struct {
		name          string
		currentRules  string
		expectedNames []string
	}{
		{"no policy yet", "", []string{"expireterraformplanstfstate"}},
		{"other rules are kept", `[{"name":"archive","type":"Lifecycle"}]`, []string{"archive", "expireterraformplanstfstate"}},
		{"own rule is replaced", `[{"name":"expireterraformplanstfstate","enabled":false}]`, []string{"expireterraformplanstfstate"}},
		{"rule of another container is kept", `[{"name":"expireterraformplansother"}]`, []string{"expireterraformplansother", "expireterraformplanstfstate"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			policy, err := policyWithPlanExpiryRule(tt.currentRules, "tf-state")
			assert.NoError(t, err)

			var parsed struct {
				Rules []struct {
					Name    string `json:"name"`
					Enabled bool   `json:"enabled"`
				} `json:"rules"`
			}
			assert.NoError(t, json.Unmarshal([]byte(policy), &parsed))
			var names []string
			for _, rule := range parsed.Rules {
				names = append(names, rule.Name)
				if rule.Name == "expireterraformplanstfstate" {
					assert.True(t, rule.Enabled)
				}
			}
			assert.Equal(t, tt.expectedNames, names)
			assert.Contains(t, policy, `"prefixMatch":["tf-state/plans/"]`)
		})
	}
}

func Test_PlanRunIdIsValidated(t *testing.T) {
	tests := []struct {
		name      string
		planRunId string
		valid     bool
	}{
		{"build id", "4711", true},
		{"single character", "1", true},
		{"build number", "20261230.1", true},
		{"all allowed characters", "Release_1.35-rc", true},
		{"longest", strings.Repeat("a", 100), true},
		{"too long", strings.Repeat("a", 101), false},
		{"empty", "", false},
		{"space", "release 1.35", false},
		{"additional az option", "1 --account-name other", false},
		{"leading dash", "--name", false},
		{"slash", "feat/x", false},
		{"backslash", "feat\\x", false},
		{"parent folder", "..", false},
		{"path out of the plans folder", "../../x", false},
		{"trailing dot", "x.", false},
		{"trailing newline", "4711\n", false},
		{"quote", "4711\"", false},
		{"url characters", "a?b#c", false},
		{"not ASCII", "Bün", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tf := &terraformWrapper{
				storageAccountKey:  "key",
				deploymentSettings: DeploymentSettings{PlanStorage: PlanStorageBackendBlob, PlanRunId: tt.planRunId},
			}

			err := tf.validatePlanStorageSettings()

			assert.Equal(t, tt.valid, err == nil, err)
		})
	}
}
