package naming

import (
	"testing"

	"github.com/conplementag/cops-hq/v2/pkg/naming/patterns"
	"github.com/conplementag/cops-hq/v2/pkg/naming/resources"
	"github.com/stretchr/testify/assert"
)

func Test_GenerateResourceName(t *testing.T) {
	type args struct {
		module       string
		name         string
		color        string
		pattern      patterns.Pattern
		resourceType resources.AzureResourceType
	}

	var newPattern patterns.Pattern = "{resource_suffix}{module}{color}{name}{environment}{region}{context}"

	tests := []struct {
		testName       string
		expectedResult string
		expectedError  error
		args           args
	}{
		{"normal azure resource", "acme-front-g-bla-weu-dev-rg", nil,
			args{"front", "bla", "g", patterns.Normal, resources.ResourceGroup},
		},
		{"short length azure resource", "acmefrontgblaweudevsa", nil,
			args{"front", "bla", "g", patterns.Normal, resources.StorageAccount},
		},
		{"short length azure resource - too long", "", NewNamingError("Max length of 24 chars for name 'acmefrontbalongnameweudevsa' exceeded"),
			args{"front", "alongname", "b", patterns.Normal, resources.StorageAccount},
		},
		{"invalid char used", "", NewNamingError("Invalid char in name 'acmefrontbla&laweudevsa' used"),
			args{"front", "la&la", "b", patterns.Normal, resources.StorageAccount},
		},
		{"storage account rejects underscores", "", NewNamingError("Invalid char in name 'acmea_bweudevsa' used"),
			args{"", "a_b", "", patterns.Normal, resources.StorageAccount}},
		{"sql server rejects underscores", "", NewNamingError("Invalid char in name 'acme-a_b-weu-dev-sqls' used"),
			args{"", "a_b", "", patterns.Normal, resources.SqlServer}},
		{"signalr rejects commas", "", NewNamingError("Invalid char in name 'acme-a,b-weu-dev-sigr' used"),
			args{"", "a,b", "", patterns.Normal, resources.SignalR}},
		{"resource group rejects commas", "", NewNamingError("Invalid char in name 'acme-a,b-weu-dev-rg' used"),
			args{"", "a,b", "", patterns.Normal, resources.ResourceGroup}},
		{"resource group accepts underscores", "acme-a_b-weu-dev-rg", nil,
			args{"", "a_b", "", patterns.Normal, resources.ResourceGroup}},
		{"log analytics workspace accepts letters, digits and separators", "acme-Logs_1-weu-dev-law", nil,
			args{"", "Logs_1", "", patterns.Normal, resources.LogAnalyticsWorkspace}},
		{"lowercase test", "acme-front-b-thename-weu-dev-sqls", nil,
			args{"front", "TheName", "b", patterns.Normal, resources.SqlServer},
		},
		{"changed pattern", "sqls-front-b-bla-dev-weu-acme", nil,
			args{"front", "bla", "b", newPattern, resources.SqlServer},
		},
		{"name can be omitted", "acmefrontgweudevsa", nil,
			args{"front", "", "g", patterns.Normal, resources.StorageAccount},
		},
		{"name can be omitted when resource name with dashes requested", "acme-front-g-weu-dev-rg", nil,
			args{"front", "", "g", patterns.Normal, resources.ResourceGroup},
		},
		{"changed pattern with omitted name", "sqls-front-g-dev-weu-acme", nil,
			args{"front", "", "g", newPattern, resources.SqlServer},
		},
		{"module can be omitted - normal azure resource", "acme-g-test-weu-dev-rg", nil,
			args{"", "test", "g", patterns.Normal, resources.ResourceGroup},
		},
		{"color can be omitted - normal azure resource", "acme-test-weu-dev-rg", nil,
			args{"", "test", "", patterns.Normal, resources.ResourceGroup},
		},
		{"module can be omitted - short length azure resource", "acmextestweudevsa", nil,
			args{"", "test", "x", patterns.Normal, resources.StorageAccount},
		},
		{"long resource name test storage account", "acmefrontbtestweudevsa", nil,
			args{"front", "test", "b", patterns.Normal, resources.StorageAccount},
		},
		{"long resource name test private endpoint", "acme-front-b-test-weu-dev-pe", nil,
			args{"front", "test", "b", patterns.Normal, resources.PrivateEndpoint},
		},
		{"long resource name test key vault", "acmefrontbtestweudevv", nil,
			args{"front", "test", "b", patterns.Normal, resources.KeyVaultWithoutHyphens},
		},
		{"normal resource name test key vault", "acme-test-weu-dev-kv", nil,
			args{"", "test", "", patterns.Normal, resources.KeyVault},
		},
		{"long resource name test key vault", "acme-front-b-test-weu-dev-sqlmi", nil,
			args{"front", "test", "b", patterns.Normal, resources.SqlManagedInstance},
		},
		{"eventgrid namespace has invalid char", "", NewNamingError("Invalid char in name 'acme-front-b-test%name-weu-dev-egns' used"),
			args{"front", "test%name", "b", patterns.Normal, resources.EventGridNamespace}},
		{"eventgrid namespace - to long", "", NewNamingError("Max length of 50 chars for name 'acme-front-b-bnuNNUp91QVMsnkwCAdkAcHadVBjH01oXrECzqXEFTKRjkQ9id-weu-dev-egns' exceeded"),
			args{"front", "bnuNNUp91QVMsnkwCAdkAcHadVBjH01oXrECzqXEFTKRjkQ9id", "b", patterns.Normal, resources.EventGridNamespace}},
		{"eventgrid topicspace has invalid char", "", NewNamingError("Invalid char in name 'acme-front-b-test%name-weu-dev-egns' used"),
			args{"front", "test%name", "b", patterns.Normal, resources.EventGridNamespace}},
		{"storage backup vault name has invalid char", "", NewNamingError("Invalid char in name 'acme-front-b-test%name-weu-dev-sbv' used"),
			args{"front", "test%name", "b", patterns.Normal, resources.StorageBackupVault}},
		{"storage backup vault name - to long", "", NewNamingError("Max length of 50 chars for name 'acme-front-b-bnuNNUp91QVMsnkwCAdkAcHadVBjH01oXrECzqXEFTKRjkQ9id-weu-dev-sbv' exceeded"),
			args{"front", "bnuNNUp91QVMsnkwCAdkAcHadVBjH01oXrECzqXEFTKRjkQ9id", "b", patterns.Normal, resources.StorageBackupVault}},
		{"postgres server lowercase", "acme-front-b-test-weu-dev-psqls", nil,
			args{"front", "test", "b", patterns.Normal, resources.PostgresServer}},
		{"postgres server enforces lowercase", "acme-front-b-thename-weu-dev-psqls", nil,
			args{"front", "TheName", "b", patterns.Normal, resources.PostgresServer}},
		{"postgres database", "acme-front-b-test-weu-dev-psqldb", nil,
			args{"front", "test", "b", patterns.Normal, resources.PostgresDatabase}},
		{"postgres database enforces lowercase", "acme-front-b-thename-weu-dev-psqldb", nil,
			args{"front", "TheName", "b", patterns.Normal, resources.PostgresDatabase}},
		{"postgres server has invalid char", "", NewNamingError("Invalid char in name 'acme-front-b-test%name-weu-dev-psqls' used"),
			args{"front", "test%name", "b", patterns.Normal, resources.PostgresServer}},
		{"postgres server - too long", "", NewNamingError("Max length of 63 chars for name 'acme-front-b-bnunnup91qvmsnkwcadkachadvbjh01oxreczqxeftkrjkq9id-weu-dev-psqls' exceeded"),
			args{"front", "bnuNNUp91QVMsnkwCAdkAcHadVBjH01oXrECzqXEFTKRjkQ9id", "b", patterns.Normal, resources.PostgresServer}},
		{"postgres database has invalid char", "", NewNamingError("Invalid char in name 'acme-front-b-test%name-weu-dev-psqldb' used"),
			args{"front", "test%name", "b", patterns.Normal, resources.PostgresDatabase}},
		{"postgres database - too long", "", NewNamingError("Max length of 63 chars for name 'acme-front-b-bnunnup91qvmsnkwcadkachadvbjh01oxreczqxeftkrjkq9id-weu-dev-psqldb' exceeded"),
			args{"front", "bnuNNUp91QVMsnkwCAdkAcHadVBjH01oXrECzqXEFTKRjkQ9id", "b", patterns.Normal, resources.PostgresDatabase}},
		{"signalr", "acme-front-b-test-weu-dev-sigr", nil,
			args{"front", "test", "b", patterns.Normal, resources.SignalR}},
		{"signalr has invalid char", "", NewNamingError("Invalid char in name 'acme-front-b-test%name-weu-dev-sigr' used"),
			args{"front", "test%name", "b", patterns.Normal, resources.SignalR}},
		{"signalr - too long", "", NewNamingError("Max length of 63 chars for name 'acme-front-b-bnuNNUp91QVMsnkwCAdkAcHadVBjH01oXrECzqXEFTKRjkQ9id-weu-dev-sigr' exceeded"),
			args{"front", "bnuNNUp91QVMsnkwCAdkAcHadVBjH01oXrECzqXEFTKRjkQ9id", "b", patterns.Normal, resources.SignalR}},
	}

	for _, tt := range tests {
		namingService, err := New("acme", "westeurope", "dev", tt.args.module, tt.args.color)
		assert.NoError(t, err)

		namingService.SetPattern(tt.args.pattern)
		got, err := namingService.GenerateResourceName(tt.args.resourceType, tt.args.name)

		if got != tt.expectedResult {
			t.Errorf("GenerateResourceName() got = %v, expected %v", got, tt.expectedResult)
		}

		if tt.expectedError == nil {
			assert.NoError(t, err)
		} else {
			if assert.Error(t, err) {
				assert.Equal(t, tt.expectedError, err)
			}
		}
	}
}

func Test_SetPattern(t *testing.T) {
	namingService, err := New("acme", "westeurope", "dev", "front", "blue")
	assert.NoError(t, err)

	var customPattern patterns.Pattern = "{resource_suffix}{module}{color}{name}{environment}{region}{context}"
	var duplicatesPattern patterns.Pattern = "{resource_suffix}{module}{name}{color}{environment}{region}{context}{name}"
	var missingPartsPattern patterns.Pattern = "{resource_suffix}{module}{name}{region}{context}"
	var invalidCharsPattern patterns.Pattern = "{resource_suffix}{module}-{name}{color}{environment}_{region}{context}"

	tests := []struct {
		testName      string
		pattern       patterns.Pattern
		expectedError error
	}{
		{"normal pattern", patterns.Normal, nil},
		{"custom pattern", customPattern, nil},
		{"pattern with duplicates", duplicatesPattern, NewNamingError("multiple occurrences of {name} found in the pattern")},
		{"pattern with missing parts", missingPartsPattern, NewNamingError("placeholder {environment} not found in the pattern")},
		{"pattern with invalid chars", invalidCharsPattern,
			NewNamingError("invalid characters found in the pattern, make sure only the placeholders and no other characters are specified")},
	}

	for _, tt := range tests {
		err := namingService.SetPattern(tt.pattern)

		if tt.expectedError == nil {
			assert.NoError(t, err)
		} else {
			if assert.Error(t, err) {
				assert.Equal(t, tt.expectedError, err)
			}
		}
	}
}
