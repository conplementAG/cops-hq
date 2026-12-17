package terraform

import (
	"encoding/json"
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
