package main

import (
	"bytes"
	"database/sql"
	"io"
	"net/http"
	"os"
	oktaAuth "podGopher/adapter/outbound/credentials/okta/user"
	"podGopher/adapter/outbound/repository/postgres/postgresTestSetup"
	repositoryUser "podGopher/adapter/outbound/repository/postgres/user"
	"podGopher/core/domain/model"
	"podGopher/env"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

var app *App
var db *sql.DB

func setup(t *testing.T) {
	db = postgresTestSetup.StartTestcontainersPostgres(t, "adapter/outbound/repository/postgres/postgresTestSetup/")
	app = NewApp("env/.testcontainers-env")
}

func Test_should_load_context(t *testing.T) {
	setup(t)

	defer postgresTestSetup.Teardown(t, db)
	defer app.Stop()

	userRepository := repositoryUser.NewPostgresUserRepository(db)
	err := userRepository.SaveUser(&model.User{Id: uuid.NewString(), Username: "admin", IsAdmin: true})
	assert.NoError(t, err)

	go app.Start()
	time.Sleep(100 * time.Millisecond)

	t.Run("should add a show", func(t *testing.T) {
		postShowRequest := `{"Title":"some title", "Slug":"some slug"}`
		request, err := http.NewRequest(http.MethodPost, "http://localhost:3000/show", bytes.NewBuffer([]byte(postShowRequest)))
		if err != nil {
			t.Fatal(err)
		}
		request.Header.Set("Authorization", "Bearer admin")
		request.Header.Set("Content-Type", "application/json")
		response, err := http.DefaultClient.Do(request)
		if err != nil {
			t.Fatal(err)
		}
		defer func(Body io.ReadCloser) {
			_ = Body.Close()
		}(response.Body)
		assert.Equal(t, http.StatusCreated, response.StatusCode)
	})
}

func Test_should_load_credential_service(t *testing.T) {
	defer func(key string) {
		err := os.Unsetenv(key)
		assert.Nil(t, err)
	}(string(env.CredentialService))

	t.Run("should load OAuth2", func(t *testing.T) {
		err := os.Setenv(string(env.CredentialService), "OAuth2")
		assert.Nil(t, err)

		var servicePorts = &servicePorts{}
		servicePorts.initCredentialService()
		assert.IsType(t, &oktaAuth.OktaUserOutAdapter{}, servicePorts.createUserCredentialsPort)
	})

	t.Run("should load mock", func(t *testing.T) {
		err := os.Setenv(string(env.CredentialService), "None")
		assert.Nil(t, err)

		var servicePorts = &servicePorts{}
		servicePorts.initCredentialService()

		assert.NotNil(t, servicePorts.createUserCredentialsPort)
	})

	t.Run("should throw error on misconfiguration", func(t *testing.T) {
		_ = os.Setenv(string(env.CredentialService), "Invalid")
		assert.Panics(t, func() {
			new(servicePorts).initCredentialService()
		})
	})
}
