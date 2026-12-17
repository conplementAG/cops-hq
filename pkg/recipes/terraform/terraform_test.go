package terraform

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/conplementag/cops-hq/v2/pkg/commands"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

const projectName = "test"

func Test_SettingsAreNotSharedByReferenceBetweenMultipleInstances(t *testing.T) {
	// we want to make sure that the design of non-shared settings is always kept, even after refactorings
	// Arrange
	tf1 := createSimpleTerraformWithDefaultSettings(&executorMock{}, "app1")
	tf2 := createSimpleTerraformWithDefaultSettings(&executorMock{}, "app2")

	// Act
	tf1.GetDeploymentSettings().AlwaysCleanLocalCache = false
	tf1.GetBackendStorageSettings().BlobContainerKey = "acme"
	tf2.GetBackendStorageSettings().BlobContainerKey = "lock"

	// Assert
	assert.True(t, tf2.GetDeploymentSettings().AlwaysCleanLocalCache)
	assert.Equal(t, "acme", tf1.GetBackendStorageSettings().BlobContainerKey)
	assert.Equal(t, "lock", tf2.GetBackendStorageSettings().BlobContainerKey)

	// we also check the defaults object was not modified by accident
	assert.True(t, DefaultDeploymentSettings.AlwaysCleanLocalCache)
}

func Test_SetVariablesCanSerializeAnySimpleOrComplexValue(t *testing.T) {
	// Arrange
	tf := createSimpleTerraformWithDefaultSettings(&executorMock{}, projectName)

	var variables = make(map[string]interface{})

	variables["simple"] = "value"
	variables["simpleNumber"] = 3
	variables["truth"] = false
	variables["list_of_numbers"] = []int{1, 2, 3, 4}
	variables["list_of_strings"] = []string{"10.0.0.1", "20.20.20.4"}
	variables["my_complex_type"] = &variablesStruct{
		AString: "What is the answer to life?",
		AnInt:   42,
		ABool:   true,
	}

	// Act
	err := tf.SetVariables(variables)

	// Assert
	assert.NoError(t, err)

	fileBytes, err := os.ReadFile(filepath.Join(".", tf.GetVariablesFileName()))

	if err != nil {
		assert.NoError(t, err)
	}

	// the strings below are the exact terraform format
	assert.Contains(t, string(fileBytes), "simple=\"value\"")
	assert.Contains(t, string(fileBytes), "simpleNumber=3")
	assert.Contains(t, string(fileBytes), "truth=false")
	assert.Contains(t, string(fileBytes), "list_of_numbers=[1,2,3,4]")
	assert.Contains(t, string(fileBytes), "list_of_strings=[\"10.0.0.1\",\"20.20.20.4\"]")
	assert.Contains(t, string(fileBytes), "my_complex_type={\"aString\":\"What is the answer to life?\",\"anInt\":42,\"aBool\":true}")
}

func Test_DeployFlow(t *testing.T) {
	tests := []struct {
		testName string
		// make sure the mock setup only contains the actual setup (like the On() calls) and not the additional validation
		// and verifications which have nothing to do with the mocks. Use postRunAdditionalVerifications for this. Main reason
		// for this is that mockSetup occurs before the actual test Act is performed, therefore it is too early to actually
		// verify anything.
		mockSetup                      func(executor *executorMock)
		planOnly                       bool
		useExistingPlan                bool
		planHasChanges                 bool
		autoApprove                    bool
		expectedError                  error
		postRunAdditionalVerifications func()
	}{
		{"apply with existing plan",
			func(executor *executorMock) {
				// we only expect the existing plan to be applied
				executor.On("Execute", mock.MatchedBy(func(command string) bool {
					return strings.Contains(command, "apply -auto-approve") && strings.Contains(command, "test.deploy.tfplan")
				})).Once()
			},
			false,
			true,
			false,
			false,
			nil,
			func() {
				assertPlanFilesPresence(t, false, false, false) // no plan should be created!
			},
		},

		{"full apply flow",
			func(executor *executorMock) {
				// a plan should be executed, saving the file
				executor.On("Execute", mock.MatchedBy(func(command string) bool {
					return strings.Contains(command, "plan -input=false") && strings.Contains(command, "test.deploy.tfplan")
				})).Once()

				// the user confirmation is expected
				executor.On("AskUserToConfirm", mock.Anything).Once()

				// the plan json will also be created
				executor.On("Execute", mock.MatchedBy(func(command string) bool {
					return strings.Contains(command, "show -json") && strings.Contains(command, "test.deploy.tfplan")
				})).Once()

				// the fully apply is expected
				executor.On("Execute", mock.MatchedBy(func(command string) bool {
					return strings.Contains(command, "apply -auto-approve") && strings.Contains(command, "test.deploy.tfplan")
				})).Once()
			},
			false,
			false,
			true,
			false,
			nil,
			func() {
				assertPlanFilesPresence(t, true, true, false) // plan expected to be dirty!
			},
		},

		{"auto approve does not prompt the user",
			func(executor *executorMock) {
				// first, a plan should be executed, saving the file
				executor.On("Execute", mock.MatchedBy(func(command string) bool {
					return strings.Contains(command, "plan -input=false") && strings.Contains(command, "test.deploy.tfplan")
				})).Once()

				// then the plan json will be created
				executor.On("Execute", mock.MatchedBy(func(command string) bool {
					return strings.Contains(command, "show -json") && strings.Contains(command, "test.deploy.tfplan")
				})).Once()

				// then the fully apply is expected
				executor.On("Execute", mock.MatchedBy(func(command string) bool {
					return strings.Contains(command, "apply -auto-approve") && strings.Contains(command, "test.deploy.tfplan")
				})).Once()
			},
			false,
			false,
			false,
			true,
			nil,
			nil,
		},

		{"only plan with existing plan throws error since it makes no sense",
			func(executor *executorMock) {},
			true,
			true,
			false,
			false,
			errors.New("planOnly with useExistingPlan makes no sense as a combination"),
			nil,
		},

		{"only perform the plan",
			func(executor *executorMock) {
				// a plan should be executed, saving the file
				executor.On("Execute", mock.MatchedBy(func(command string) bool {
					return strings.Contains(command, "plan -input=false") && strings.Contains(command, "test.deploy.tfplan")
				})).Once()

				// then the plan json will be created
				executor.On("Execute", mock.MatchedBy(func(command string) bool {
					return strings.Contains(command, "show -json") && strings.Contains(command, "test.deploy.tfplan")
				})).Once()
			},
			true,
			false,
			false,
			false,
			nil,
			func() {
				assertPlanFilesPresence(t, true, true, true)
			},
		},
	}

	for _, tt := range tests {
		// Arrange
		fmt.Println("Executing test " + tt.testName)

		// always clean the .plans to make sure the tests are not dependent on each other
		err := deleteDirectoryIfExists(".plans")
		assert.NoError(t, err)

		executor := &executorMock{}
		executor.planHasChanges = tt.planHasChanges

		tf := createSimpleTerraformWithDefaultSettings(executor, projectName)
		tt.mockSetup(executor)
		tf.SetVariables(nil)

		// Act
		err = tf.DeployFlow(tt.planOnly, tt.useExistingPlan, tt.autoApprove)

		// Assert
		if tt.expectedError == nil {
			assert.NoError(t, err)
		} else {
			assert.Equal(t, tt.expectedError, err)
		}

		executor.AssertExpectations(t)

		if tt.postRunAdditionalVerifications != nil {
			tt.postRunAdditionalVerifications()
		}
	}
}

func Test_MultiplePlansCleanupCorrectly(t *testing.T) {
	// we should start from a clean slate
	err := deleteDirectoryIfExists(".plans")
	assert.NoError(t, err)

	// first run, plan has no changes, all files are expected
	executor1 := &executorMock{isLooseMock: true, planHasChanges: false}
	tf1 := createSimpleTerraformWithDefaultSettings(executor1, projectName)
	tf1.SetVariables(nil)
	err = tf1.DeployFlow(true, false, false)
	assert.NoError(t, err)

	// assert the first run that the files are there
	assertPlanFilesPresence(t, true, true, true)

	// second run, plan has changes, VERY IMPORTANT that we don't find the has-no-changes file here!
	executor2 := &executorMock{isLooseMock: true, planHasChanges: true}
	tf2 := createSimpleTerraformWithDefaultSettings(executor2, projectName)
	tf2.SetVariables(nil)
	err = tf2.DeployFlow(true, false, false)
	assert.NoError(t, err)

	// assert the second run
	assertPlanFilesPresence(t, true, true, false)
}

func Test_PlanOnlySkipsPlanJsonWhenConfigured(t *testing.T) {
	// Arrange
	err := deleteDirectoryIfExists(".plans")
	assert.NoError(t, err)

	executor := &executorMock{}
	executor.On("Execute", mock.MatchedBy(func(command string) bool {
		return strings.Contains(command, "plan -input=false")
	})).Once()

	settings := DefaultDeploymentSettings
	settings.SkipPlanJson = true
	tf := createTerraform(executor, settings)
	tf.SetVariables(nil)

	// Act
	err = tf.DeployFlow(true, false, false)

	// Assert
	assert.NoError(t, err)
	executor.AssertExpectations(t)
	assertPlanFilesPresence(t, false, true, true)
}

func Test_BackendBlobPlanStorage(t *testing.T) {
	planPath := filepath.Join(".plans", projectName+".deploy.tfplan")
	blobName := "plans/terraform.tfstate/run-42/" + projectName + ".deploy.tfplan"

	tests := []struct {
		testName        string
		planOnly        bool
		useExistingPlan bool
		runId           string
		storedPlanHash  string
		mockSetup       func(executor *executorMock)
		expectError     bool
		verify          func(t *testing.T)
	}{
		{"plan moves the plan to the backend, keeps only its hash and writes no JSON",
			true, false, "run-42", "",
			func(executor *executorMock) {
				executor.On("Execute", mock.MatchedBy(func(command string) bool {
					return strings.Contains(command, "plan -input=false")
				})).Once()
				executor.On("ExecuteSilent", mock.MatchedBy(func(command string) bool {
					return strings.Contains(command, "az storage blob upload") && strings.Contains(command, "--name "+blobName)
				})).Once()
			},
			false,
			func(t *testing.T) {
				assert.NoFileExists(t, planPath)
				assert.NoFileExists(t, planPath+".json")
				hash, err := os.ReadFile(planPath + ".sha256")
				assert.NoError(t, err)
				assert.Equal(t, sha256Hex("binary plan"), string(hash))
			},
		},
		{"apply downloads the verified plan, applies and deletes it",
			false, true, "run-42", sha256Hex("binary plan"),
			func(executor *executorMock) {
				executor.On("ExecuteSilent", mock.MatchedBy(func(command string) bool {
					return strings.Contains(command, "az storage blob download") && strings.Contains(command, "--name "+blobName)
				})).Once()
				executor.On("Execute", mock.MatchedBy(func(command string) bool {
					return strings.Contains(command, "apply -auto-approve")
				})).Once()
				executor.On("ExecuteSilent", mock.MatchedBy(func(command string) bool {
					return strings.Contains(command, "az storage blob delete") && strings.Contains(command, "--name "+blobName)
				})).Once()
			},
			false,
			func(t *testing.T) {
				assert.NoFileExists(t, planPath)
			},
		},
		{"apply refuses a plan that differs from the created one",
			false, true, "run-42", sha256Hex("another plan"),
			func(executor *executorMock) {
				executor.On("ExecuteSilent", mock.MatchedBy(func(command string) bool {
					return strings.Contains(command, "az storage blob download")
				})).Once()
			},
			true,
			func(t *testing.T) {
				assert.NoFileExists(t, planPath)
			},
		},
		{"a run id is required",
			true, false, "", "",
			func(executor *executorMock) {},
			true,
			nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.testName, func(t *testing.T) {
			// Arrange
			err := deleteDirectoryIfExists(".plans")
			assert.NoError(t, err)

			if tt.storedPlanHash != "" {
				// the download is mocked, so the "downloaded" plan is put in place up front
				assert.NoError(t, os.MkdirAll(".plans", os.ModePerm))
				assert.NoError(t, os.WriteFile(planPath, []byte("binary plan"), 0644))
				assert.NoError(t, os.WriteFile(planPath+".sha256", []byte(tt.storedPlanHash), 0644))
			}

			executor := &executorMock{planHasChanges: true}
			tt.mockSetup(executor)

			settings := DefaultDeploymentSettings
			settings.PlanStorage = PlanStorageBackendBlob
			settings.PlanRunId = tt.runId
			tf := createTerraform(executor, settings)
			tf.(*terraformWrapper).storageAccountKey = "key"
			tf.SetVariables(nil)

			// Act
			err = tf.DeployFlow(tt.planOnly, tt.useExistingPlan, true)

			// Assert
			if tt.expectError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
			// the mock is strict, so an apply after a refused plan would already have failed the test
			executor.AssertExpectations(t)
			if tt.verify != nil {
				tt.verify(t)
			}
		})
	}
}

type executorMock struct {
	mock.Mock
	commands.Executor
	planHasChanges bool
	isLooseMock    bool
}

func (e *executorMock) Execute(command string) (string, error) {
	if !e.isLooseMock {
		e.Called(command)
	}

	if strings.Contains(command, " plan ") {
		// like terraform, write the binary plan to the -out file
		for _, part := range strings.Fields(command) {
			if strings.HasPrefix(part, "-out=") {
				_ = os.WriteFile(strings.TrimPrefix(part, "-out="), []byte("binary plan"), 0644)
			}
		}

		if e.planHasChanges {
			// Simulate terraform plan exit code 2 (changes present) - cross-platform compatible
			var cmd *exec.Cmd
			if runtime.GOOS == "windows" {
				cmd = exec.Command("cmd", "/c", "exit 2")
			} else {
				cmd = exec.Command("sh", "-c", "exit 2")
			}
			return "Terraform will perform the following actions ... To perform exactly these actions, run the following command to apply", cmd.Run()
		} else {
			return "Your infrastructure matches the configuration. ... found no differences, so no changes are needed", nil
		}
	}

	return "success - this output does not matter", nil
}

func (e *executorMock) ExecuteSilent(command string) (string, error) {
	if !e.isLooseMock {
		e.Called(command)
	}

	return "success - this output does not matter", nil
}

func (e *executorMock) AskUserToConfirm(displayMessage string) bool {
	if !e.isLooseMock {
		e.Called(displayMessage)
	}

	return true
}

type variablesStruct struct {
	AString string `mapstructure:"aString" json:"aString" yaml:"aString"`
	AnInt   int    `mapstructure:"anInt" json:"anInt" yaml:"anInt"`
	ABool   bool   `mapstructure:"aBool" json:"aBool" yaml:"aBool"`
}

func createSimpleTerraformWithDefaultSettings(executorMock *executorMock, projectName string) Terraform {
	return New(executorMock, projectName, "1234", "3214",
		"westeurope", "testrg", "storeaccount",
		// important to keep the current directory configured, since some tests rely on this
		// location to verify that expected directories / files are created
		filepath.Join("."),
		DefaultBackendStorageSettings,
		DefaultDeploymentSettings)
}

func createTerraform(executorMock *executorMock, deploymentSettings DeploymentSettings) Terraform {
	return New(executorMock, projectName, "1234", "3214",
		"westeurope", "testrg", "storeaccount",
		filepath.Join("."),
		DefaultBackendStorageSettings,
		deploymentSettings)
}

func sha256Hex(content string) string {
	hash := sha256.Sum256([]byte(content))
	return hex.EncodeToString(hash[:])
}

func deleteDirectoryIfExists(dirPath string) error {
	_, err := os.Stat(dirPath)
	if os.IsNotExist(err) {
		fmt.Printf("Directory does not exist: %v\n", dirPath)
		return nil
	} else if err != nil {
		return err
	}

	// Directory exists, so attempt to delete it
	err = os.RemoveAll(dirPath)
	if err != nil {
		return err
	}

	fmt.Printf("Directory deleted: %v\n", dirPath)
	return nil
}

func assertPlanFilesPresence(t *testing.T, jsonFile bool, txtFile bool, hasNoChangesFile bool) {
	_, err := os.Stat(filepath.Join(".plans", projectName+".deploy.tfplan.json"))
	if jsonFile {
		assert.NoError(t, err)
	} else {
		assert.Error(t, err)
	}

	_, err = os.Stat(filepath.Join(".plans", projectName+".deploy.tfplan.txt"))
	if txtFile {
		assert.NoError(t, err)
	} else {
		assert.Error(t, err)
	}

	_, err = os.Stat(filepath.Join(".plans", projectName+".deploy.tfplan.plan-has-no-changes"))
	if hasNoChangesFile {
		assert.NoError(t, err)
	} else {
		assert.Error(t, err)
	}
}
