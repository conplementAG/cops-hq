package helm

import "time"

type DeploymentSettings struct {
	// enable verbose output.
	Debug bool
	// simulate an install.
	DryRun bool
	// if set, will wait until all Pods, PVCs, Services, and minimum number of Pods of a Deployment, StatefulSet, or ReplicaSet are in a ready state before marking the release as successful.
	Wait bool
	// if set, will wait until all Jobs have been completed before marking the release as successful.
	WaitForJobs bool
	// if set, will force conflicts during server-side apply to take ownership of resources managed by other field managers.
	ForceConflicts bool
	// time to wait for any individual Kubernetes operation (like Jobs for hooks)
	Timeout time.Duration
	// Override path to values.yaml/values.override.yaml
	OverrideValuePath string
	// if set, a failed upgrade is rolled back to the previous release (--rollback-on-failure, --atomic with helm 3). Requires Wait.
	RollbackOnFailure bool
	// maximum number of revisions kept per release, 0 for no limit. nil leaves it to helm (default 10).
	HistoryMax *int
	// custom description stored with the release revision, shown by helm history
	Description string
}

var DefaultDeploymentSettings = DeploymentSettings{
	Debug:             false,
	DryRun:            false,
	Wait:              false,
	WaitForJobs:       false,
	ForceConflicts:    false,
	Timeout:           5 * time.Minute,
	OverrideValuePath: "",
	RollbackOnFailure: false,
	HistoryMax:        nil,
	Description:       "",
}
