package user

import (
	"bytes"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	domainError "podGopher/core/domain/error"
	"podGopher/core/domain/role"
	"podGopher/core/port/inbound"
	"podGopher/core/port/inbound/user"
	"podGopher/integration/web/auth"
	"podGopher/integration/web/handler"
	"podGopher/integration/web/handler/handlerTestSetup"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

type createUserTestService struct {
	called              int
	command             *user.CreateUserCommand
	returnsOnCreateUser *user.CreateUserResponse
	failsWith           error
}

func (s *createUserTestService) init() {
	s.called = 0
	s.command = nil
	s.returnsOnCreateUser = nil
	s.failsWith = nil
}

func (s *createUserTestService) CreateUser(command *user.CreateUserCommand) (user *user.CreateUserResponse, err error) {
	s.called++
	s.command = command
	return s.returnsOnCreateUser, s.failsWith
}

var mockCreateUserService = new(createUserTestService)

var createUserHandler = NewCreateUserHandler(inbound.PortMap{
	inbound.CreateUser: mockCreateUserService,
}, auth.NewAdminAuth("user", "password"))

func Test_should_implement_handler_for_create_user(t *testing.T) {
	assert.NotNil(t, createUserHandler)
	assert.Implements(t, (*handler.Handler)(nil), createUserHandler)
}

func Test_should_panic_if_no_port_was_found_on_create_user_handler(t *testing.T) {
	invalidPortMap := inbound.PortMap{
		inbound.PortInvalid: mockCreateUserService,
	}

	assert.Panics(t, func() {
		NewCreateUserHandler(invalidPortMap, auth.NewAdminAuth("user", "password"))
	})
}

func Test_should_return_route_on_create_user(t *testing.T) {
	var route = createUserHandler.GetRoute()

	var expectedRoute = &handler.Route{
		Method: "POST",
		Path:   "/user",
	}

	assert.Equal(t, expectedRoute, route)
}

func Test_should_propagate_error_on_create_user(t *testing.T) {
	defer mockCreateUserService.init()
	var context, _ = handlerTestSetup.GetTestGinContext(t)
	expectedError := errors.New("some error")

	test := struct {
		requestBody          string
		expectedPortResponse error
	}{
		`{"username":"some username", "email":"some@example.com", "password":"some password", "isAdmin": false}`,
		expectedError,
	}

	mockCreateUserService.failsWith = test.expectedPortResponse

	context.Request = httptest.NewRequest("POST", "/fake", bytes.NewBuffer([]byte(test.requestBody)))

	createUserHandler.Handle(context)

	assert.NotEmpty(t, context.Errors)
	assert.Equal(t, expectedError, (*context.Errors[0]).Err)
}

func Test_should_call_service_on_create_user(t *testing.T) {
	defer mockCreateUserService.init()
	var context, recorder = handlerTestSetup.GetTestGinContext(t)

	test := struct {
		webRequestBody       string
		expectedPortCommand  *user.CreateUserCommand
		expectedPortResponse *user.CreateUserResponse
		expectedRawResponse  string
	}{
		`{"username":"some username", "email":"some@example.com", "password":"some password", "isAdmin": true }`,
		&user.CreateUserCommand{
			Username: "some username",
			Email:    "some@example.com",
			Password: "some password",
			IsAdmin:  true,
		},
		&user.CreateUserResponse{
			Id:       "some-id",
			Username: "Mocked Username",
			ShowRoles: []domainRole.ShowRole{
				{
					ShowId: "show-id",
					Role:   domainRole.EDITOR,
				},
				{
					ShowId: "other-show-id",
					Role:   domainRole.PRODUCER,
				},
			},
			IsAdmin: true,
		},
		`{"id":"some-id","username":"Mocked Username","showRoles":[{"showId":"show-id","role":"EDITOR"},{"showId":"other-show-id","role":"PRODUCER"}],"isAdmin":true}`,
	}

	mockCreateUserService.returnsOnCreateUser = test.expectedPortResponse

	context.Request = httptest.NewRequest("POST", "/fake", bytes.NewBuffer([]byte(test.webRequestBody)))

	createUserHandler.Handle(context)

	assert.Equal(t, 1, mockCreateUserService.called)
	assert.Equal(t, test.expectedPortCommand, mockCreateUserService.command)
	assert.Empty(t, context.Errors)
	assert.JSONEq(t, test.expectedRawResponse, recorder.Body.String())
	assert.Equal(t, http.StatusCreated, recorder.Code)
}

func Test_should_return_empty_roles_and_false_admin_on_create_user(t *testing.T) {
	defer mockCreateUserService.init()
	mockCreateUserService.returnsOnCreateUser = &user.CreateUserResponse{
		Id:        "some-id",
		Username:  "new-user",
		IsAdmin:   false,
		ShowRoles: []domainRole.ShowRole{},
	}
	context, recorder := handlerTestSetup.GetTestGinContext(t)
	context.Request = httptest.NewRequest(http.MethodPost, "/user", bytes.NewBufferString(
		`{"username":"new-user","email":"user@example.com","password":"secret","isAdmin":false}`))

	createUserHandler.Handle(context)

	assert.Empty(t, context.Errors)
	assert.JSONEq(t, `{"id":"some-id","username":"new-user","showRoles":[],"isAdmin":false}`, recorder.Body.String())
	assert.Equal(t, http.StatusCreated, recorder.Code)
}

func Test_should_reject_invalid_create_user_requests(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{"empty object", `{}`},
		{"null object", `null`},
		{"missing username", `{"email":"e","password":"p","isAdmin":false}`},
		{"null username", `{"username":null,"email":"e","password":"p","isAdmin":false}`},
		{"wrong type username", `{"username":1,"email":"e","password":"p","isAdmin":false}`},
		{"empty username", `{"username":"","email":"e","password":"p","isAdmin":false}`},
		{"missing email", `{"username":"u","password":"p","isAdmin":false}`},
		{"null email", `{"username":"u","email":null,"password":"p","isAdmin":false}`},
		{"wrong type email", `{"username":"u","email":1,"password":"p","isAdmin":false}`},
		{"empty email", `{"username":"u","email":"","password":"p","isAdmin":false}`},
		{"missing password", `{"username":"u","email":"e","isAdmin":false}`},
		{"null password", `{"username":"u","email":"e","password":null,"isAdmin":false}`},
		{"wrong type password", `{"username":"u","email":"e","password":1,"isAdmin":false}`},
		{"empty password", `{"username":"u","email":"e","password":"","isAdmin":false}`},
		{"missing isAdmin", `{"username":"u","email":"e","password":"p"}`},
		{"null isAdmin", `{"username":"u","email":"e","password":"p","isAdmin":null}`},
		{"wrong type isAdmin", `{"username":"u","email":"e","password":"p","isAdmin":"false"}`},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			mockCreateUserService.init()
			context, recorder := handlerTestSetup.GetTestGinContext(t)
			context.Request = httptest.NewRequest(http.MethodPost, "/user", bytes.NewBufferString(tc.body))

			createUserHandler.Handle(context)

			assert.Equal(t, http.StatusBadRequest, recorder.Code)
			assert.Zero(t, mockCreateUserService.called)
		})
	}
}

func Test_should_enforce_username_and_password_length_limits(t *testing.T) {
	tests := []struct {
		name           string
		usernameLength int
		passwordLength int
		valid          bool
	}{
		{"minimum lengths", 1, 1, true},
		{"maximum lengths", 256, 256, true},
		{"username too long", 257, 1, false},
		{"password too long", 1, 257, false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			mockCreateUserService.init()
			mockCreateUserService.returnsOnCreateUser = &user.CreateUserResponse{}
			context, recorder := handlerTestSetup.GetTestGinContext(t)
			body := fmt.Sprintf(`{"username":%q,"email":"e","password":%q,"isAdmin":false}`,
				strings.Repeat("u", tc.usernameLength), strings.Repeat("p", tc.passwordLength))
			context.Request = httptest.NewRequest(http.MethodPost, "/user", bytes.NewBufferString(body))

			createUserHandler.Handle(context)

			if tc.valid {
				assert.Equal(t, http.StatusCreated, recorder.Code)
				assert.Equal(t, 1, mockCreateUserService.called)
			} else {
				assert.Equal(t, http.StatusBadRequest, recorder.Code)
				assert.Zero(t, mockCreateUserService.called)
			}
		})
	}
}

func Test_should_accept_false_for_is_admin(t *testing.T) {
	defer mockCreateUserService.init()
	mockCreateUserService.returnsOnCreateUser = &user.CreateUserResponse{}
	context, recorder := handlerTestSetup.GetTestGinContext(t)
	context.Request = httptest.NewRequest(http.MethodPost, "/user", bytes.NewBufferString(
		`{"username":"u","email":"e","password":"p","isAdmin":false}`))

	createUserHandler.Handle(context)

	assert.Equal(t, http.StatusCreated, recorder.Code)
	assert.Equal(t, 1, mockCreateUserService.called)
	assert.False(t, mockCreateUserService.command.IsAdmin)
}

func Test_should_fail_on_missing_credentials(t *testing.T) {
	defer mockCreateUserService.init()
	var context, recorder = handlerTestSetup.GetTestGinContext(t)
	var expectedError = domainError.NewAuthorizationError()

	createUserHandler.Authorize(context)

	assert.NotEmpty(t, context.Errors)
	assert.Equal(t, expectedError, (*context.Errors[0]).Err)
	assert.Equal(t, http.StatusForbidden, recorder.Code)
}

func Test_should_fail_on_invalid_credentials(t *testing.T) {
	defer mockCreateUserService.init()
	var expectedError = domainError.NewAuthorizationError()

	test := []struct {
		name     string
		username string
		password string
	}{
		{
			name:     "invalid password",
			username: "user",
			password: "invalid-password",
		},
		{
			name:     "invalid username",
			username: "invalid-user",
			password: "password",
		},
		{
			name:     "empty credentials",
			username: "",
			password: "",
		},
	}

	for _, tc := range test {
		t.Run(tc.name, func(t *testing.T) {
			var context, recorder = handlerTestSetup.GetTestGinContext(t)
			context.Request.SetBasicAuth(tc.username, tc.password)

			createUserHandler.Authorize(context)

			assert.NotEmpty(t, context.Errors)
			assert.Equal(t, expectedError, (*context.Errors[0]).Err)
			assert.Equal(t, http.StatusForbidden, recorder.Code)
		})
	}

}

func Test_should_pass_on_valid_credentials(t *testing.T) {
	defer mockCreateUserService.init()
	var context, _ = handlerTestSetup.GetTestGinContext(t)
	context.Request.SetBasicAuth("user", "password")

	createUserHandler.Authorize(context)

	assert.Empty(t, context.Errors)
}
