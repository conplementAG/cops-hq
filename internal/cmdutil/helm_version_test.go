package cmdutil

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_DetectHelmVersion(t *testing.T) {
	tests := []struct {
		name            string
		output          string
		executeError    error
		expectedVersion string
	}{
		{"helm 3", "v3.21.0", nil, "3.21.0"},
		{"helm 4", "v4.3.0", nil, "4.3.0"},
		{"trailing newline", "v4.3.0\n", nil, "4.3.0"},
		{"trailing percent sign", "v4.3.0%", nil, "4.3.0"},
		{"not a version", "unknown", nil, ""},
		{"helm fails", "", errors.New("helm not found"), ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			version, err := DetectHelmVersion(func(string) (string, error) { return tt.output, tt.executeError })

			if tt.expectedVersion == "" {
				assert.Error(t, err)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, tt.expectedVersion, version.String())
		})
	}
}
