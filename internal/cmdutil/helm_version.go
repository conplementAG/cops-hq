package cmdutil

import (
	"fmt"
	"strings"

	"github.com/Masterminds/semver/v3"
)

// DetectHelmVersion returns the version of the installed helm. The caller chooses with execute whether the output is logged.
func DetectHelmVersion(execute func(command string) (string, error)) (*semver.Version, error) {
	output, err := execute("helm version --template={{.Version}}")
	if err != nil {
		return nil, err
	}

	output = strings.TrimSuffix(strings.TrimSpace(output), "%") // some systems add % to the output
	version, err := semver.NewVersion(output)
	if err != nil {
		return nil, fmt.Errorf("[CopsHq] cannot read the helm version '%s': %w", output, err)
	}
	return version, nil
}
