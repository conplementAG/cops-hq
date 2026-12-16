package terraform

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strings"
)

const planBlobPrefix = "plans"

const planExpiryDays = 7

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
		if tf.storageAccountKey == "" {
			return errors.New("[CopsHq][Terraform] plan storage 'backend-blob' requires Init() to be called first")
		}
		return nil
	default:
		return fmt.Errorf("[CopsHq][Terraform] unknown plan storage '%s'", tf.deploymentSettings.PlanStorage)
	}
}

func (tf *terraformWrapper) planBlobName(terraformRelativePlanFilePath string) string {
	return path.Join(planBlobPrefix, tf.deploymentSettings.PlanRunId, filepath.Base(terraformRelativePlanFilePath))
}

// ensurePlanExpiryPolicy sets the storage account's lifecycle management policy to a single rule deleting the plans
// after planExpiryDays. The policy replaces any other lifecycle rule of the account.
func (tf *terraformWrapper) ensurePlanExpiryPolicy() error {
	policy := fmt.Sprintf(`{"rules":[{"enabled":true,"name":"expire-terraform-plans","type":"Lifecycle","definition":{"actions":{"baseBlob":{"delete":{"daysAfterModificationGreaterThan":%d}}},"filters":{"blobTypes":["blockBlob"],"prefixMatch":["%s/%s/"]}}}]}`,
		planExpiryDays, tf.storageSettings.BlobContainerName, planBlobPrefix)

	_, err := tf.executor.ExecuteCmd(exec.Command("az", "storage", "account", "management-policy", "create",
		"--account-name", tf.stateStorageAccountName,
		"--resource-group", tf.resourceGroupName,
		"--policy", policy))
	return err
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

func (tf *terraformWrapper) deletePlanFromBackend(terraformRelativePlanFilePath string) error {
	_, err := tf.executor.ExecuteSilent(tf.blobCommand("delete", terraformRelativePlanFilePath))
	return err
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
