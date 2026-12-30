package terraform

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/conplementag/cops-hq/v2/pkg/error_handling"
)

const planBlobPrefix = "plans"

const planExpiryDays = 7

// planRunIdRegex keeps the run id one argument of the az command and one folder below planBlobPrefix, the only place where
// plans expire. Azure advises against path segments that end with a dot.
var planRunIdRegex = regexp.MustCompile(`^[A-Za-z0-9]([A-Za-z0-9._-]{0,98}[A-Za-z0-9_-])?$`)

func (tf *terraformWrapper) usesBackendBlobPlanStorage() bool {
	return tf.deploymentSettings.PlanStorage == PlanStorageBackendBlob
}

func (tf *terraformWrapper) validatePlanStorageSettings() error {
	switch tf.deploymentSettings.PlanStorage {
	case "", PlanStorageLocal:
		return nil
	case PlanStorageBackendBlob:
		if tf.deploymentSettings.PlanRunId == "" {
			return errors.New("[CopsHq][Terraform] deployment setting 'PlanRunId' is required for plan storage 'backend-blob'")
		}
		if !planRunIdRegex.MatchString(tf.deploymentSettings.PlanRunId) {
			return fmt.Errorf("[CopsHq][Terraform] deployment setting 'PlanRunId' is invalid: %q. Allowed are up to 100 letters, "+
				"digits, '.', '_' and '-', starting with a letter or digit and not ending with a dot", tf.deploymentSettings.PlanRunId)
		}
		if tf.storageAccountKey == "" {
			return errors.New("[CopsHq][Terraform] plan storage 'backend-blob' requires Init() to be called first")
		}
		return nil
	default:
		return fmt.Errorf("[CopsHq][Terraform] unknown plan storage '%s'", tf.deploymentSettings.PlanStorage)
	}
}

func (tf *terraformWrapper) planBlobName(terraformRelativePlanFilePath string) string {
	return path.Join(planBlobPrefix, tf.storageSettings.BlobContainerKey, tf.deploymentSettings.PlanRunId, filepath.Base(terraformRelativePlanFilePath))
}

// ensurePlanExpiryPolicy adds or updates the rule deleting the plans of this container after planExpiryDays, and keeps
// every other lifecycle rule of the storage account: creating a management policy replaces the whole policy.
func (tf *terraformWrapper) ensurePlanExpiryPolicy() error {
	panicOnError := error_handling.PanicOnAnyError
	error_handling.PanicOnAnyError = false
	currentRules, err := tf.executor.ExecuteCmd(exec.Command("az", "storage", "account", "management-policy", "show",
		"--account-name", tf.stateStorageAccountName,
		"--resource-group", tf.resourceGroupName,
		"--query", "policy.rules", "--output", "json"))
	error_handling.PanicOnAnyError = panicOnError
	if err != nil {
		if !strings.Contains(err.Error(), "ManagementPolicyNotFound") {
			return err
		}
		currentRules = ""
	}

	policy, err := policyWithPlanExpiryRule(currentRules, tf.storageSettings.BlobContainerName)
	if err != nil {
		return err
	}

	_, err = tf.executor.ExecuteCmd(exec.Command("az", "storage", "account", "management-policy", "create",
		"--account-name", tf.stateStorageAccountName,
		"--resource-group", tf.resourceGroupName,
		"--policy", policy))
	return err
}

// policyWithPlanExpiryRule returns the policy of the given rules with the plan expiry rule of the container added or
// replaced. The rule is named per container, so containers sharing an account keep their own rules.
func policyWithPlanExpiryRule(currentRulesJson string, containerName string) (string, error) {
	var rules []map[string]any
	if strings.TrimSpace(currentRulesJson) != "" {
		if err := json.Unmarshal([]byte(currentRulesJson), &rules); err != nil {
			return "", fmt.Errorf("[CopsHq][Terraform] cannot read the lifecycle rules of the storage account: %w", err)
		}
	}

	// rule names are alphanumeric only
	ruleName := "expireterraformplans" + strings.ReplaceAll(containerName, "-", "")
	rules = slices.DeleteFunc(rules, func(rule map[string]any) bool { return rule["name"] == ruleName })
	rules = append(rules, map[string]any{
		"enabled": true,
		"name":    ruleName,
		"type":    "Lifecycle",
		"definition": map[string]any{
			"actions": map[string]any{"baseBlob": map[string]any{"delete": map[string]any{"daysAfterModificationGreaterThan": planExpiryDays}}},
			"filters": map[string]any{"blobTypes": []string{"blockBlob"}, "prefixMatch": []string{containerName + "/" + planBlobPrefix + "/"}},
		},
	})

	policy, err := json.Marshal(map[string]any{"rules": rules})
	return string(policy), err
}

func (tf *terraformWrapper) moveLocalPlanToBackend(terraformRelativePlanFilePath string) error {
	planFullFilePath := filepath.Join(tf.terraformDirectory, terraformRelativePlanFilePath)

	hash, err := fileSha256(planFullFilePath)
	if err != nil {
		return err
	}

	_, err = tf.executor.ExecuteSilent(tf.blobFileCommand("upload", terraformRelativePlanFilePath))
	if err != nil {
		return err
	}

	err = os.WriteFile(planFullFilePath+".sha256", []byte(hash), 0644)
	if err != nil {
		return err
	}

	return os.Remove(planFullFilePath)
}

func (tf *terraformWrapper) downloadPlanFromBackend(terraformRelativePlanFilePath string) error {
	planFullFilePath := filepath.Join(tf.terraformDirectory, terraformRelativePlanFilePath)

	expectedHash, err := os.ReadFile(planFullFilePath + ".sha256")
	if err != nil {
		return fmt.Errorf("[CopsHq][Terraform] the hash of the plan to apply is missing: %w", err)
	}

	_, err = tf.executor.ExecuteSilent(tf.blobFileCommand("download", terraformRelativePlanFilePath))
	if err != nil {
		return err
	}

	actualHash, err := fileSha256(planFullFilePath)
	if err != nil {
		return err
	}

	if actualHash != strings.TrimSpace(string(expectedHash)) {
		return errors.New("[CopsHq][Terraform] the stored plan differs from the plan that was created, refusing to apply it")
	}

	return nil
}

func (tf *terraformWrapper) blobCommand(action string, terraformRelativePlanFilePath string) string {
	return "az storage blob " + action +
		" --account-name " + tf.stateStorageAccountName +
		" --account-key " + tf.storageAccountKey +
		" --container-name " + tf.storageSettings.BlobContainerName +
		" --name " + tf.planBlobName(terraformRelativePlanFilePath)
}

func (tf *terraformWrapper) blobFileCommand(action string, terraformRelativePlanFilePath string) string {
	return tf.blobCommand(action, terraformRelativePlanFilePath) +
		" --file " + filepath.Join(tf.terraformDirectory, terraformRelativePlanFilePath) +
		" --overwrite true"
}

func fileSha256(filePath string) (string, error) {
	content, err := os.ReadFile(filePath)
	if err != nil {
		return "", err
	}

	hash := sha256.Sum256(content)
	return hex.EncodeToString(hash[:]), nil
}
