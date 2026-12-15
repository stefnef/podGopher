package env

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

var envValues = []Name{
	DBName,
	DBUser,
	DBPassword,
	DBHost,
	DBPort,
	MigrationDir,
	AdminUser,
	AdminPassword,
	MockBearerAuth,
	CredentialService,
	OAuth2Domain,
	OAuth2ClientId,
	OAuth2ClientSecret,
	OAuth2Database,
	OAuth2Audience,
	OAuth2UsernameClaim,
}

var envFiles = []string{".env", ".example-env"}

func Test_should_load_env_files(t *testing.T) {
	for _, envFile := range envFiles {
		t.Run(envFile, func(t *testing.T) {
			err := Load(".env")
			assert.Nil(t, err)
			testEnvFile(t)
		})
	}
}

func Test_should_return_boolean_on_getBoolean(t *testing.T) {
	defer resetEnvVariable(t, MockBearerAuth)
	err := Load(".env")
	assert.Nil(t, err)
	assert.True(t, MockBearerAuth.GetBoolean())
}

func Test_should_panic_if_boolean_cannot_be_parsed_on_getBoolean(t *testing.T) {
	defer resetEnvVariable(t, MockBearerAuth)
	err := Load(".env")
	assert.Nil(t, err)
	assert.Panics(t, func() {
		DBName.GetBoolean()
	})
}

func testEnvFile(t *testing.T) {
	for _, envValue := range envValues {
		value := envValue.GetValue()
		assert.NotEmpty(t, value, "env value %s is empty", envValue)
		resetEnvVariable(t, envValue)
	}
}

func resetEnvVariable(t *testing.T, envValue Name) {
	err := os.Unsetenv(string(envValue))
	assert.Nil(t, err)
}
