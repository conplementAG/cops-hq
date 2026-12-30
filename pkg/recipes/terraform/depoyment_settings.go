package terraform

type PlanStorage string

const (
	// PlanStorageLocal keeps the binary plan in the local .plans directory.
	PlanStorageLocal PlanStorage = "local"
	// PlanStorageBackendBlob moves the binary plan into the blob container of the terraform backend storage account,
	// so the .plans directory (e.g. published as a CI artifact) holds no plan with secrets in plain text. Only the plan's
	// SHA256 stays local; applying the plan downloads it and refuses to apply a plan with another hash.
	PlanStorageBackendBlob PlanStorage = "backend-blob"
)

type DeploymentSettings struct {
	AlwaysCleanLocalCache bool
	// SkipPlanJson stops writing the plan as JSON (terraform show -json) next to the plan, which contains all
	// sensitive values in plain text. PlanStorageBackendBlob implies it.
	SkipPlanJson bool
	PlanStorage  PlanStorage
	// PlanRunId is part of the blob name of a plan stored with PlanStorageBackendBlob, so that parallel runs against
	// the same backend do not overwrite each other's plans. Required for PlanStorageBackendBlob, plan and apply must
	// use the same value (e.g. the CI run id). Up to 100 letters, digits, '.', '_' and '-', starting with a letter or
	// digit and not ending with a dot.
	PlanRunId string
}

var DefaultDeploymentSettings = DeploymentSettings{
	AlwaysCleanLocalCache: true,
	SkipPlanJson:          false,
	PlanStorage:           PlanStorageLocal,
	PlanRunId:             "",
}
