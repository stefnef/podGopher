package user

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	domainError "podGopher/core/domain/error"
	"podGopher/core/domain/role"
	"podGopher/core/port/inbound"
	"podGopher/core/port/inbound/user"
	"podGopher/integration/web/auth"
	"podGopher/integration/web/handler"
	"podGopher/integration/web/handler/handlerTestSetup"
	"testing"

	"github.com/stretchr/testify/assert"
)

type assignUserTestService struct {
	called              int
	command             *user.AssignUserCommand
	returnsOnAssignUser *user.AssignUserResponse
	failsWith           error
}

func (s *assignUserTestService) init() {
	s.called = 0
	s.command = nil
	s.returnsOnAssignUser = nil
	s.failsWith = nil
}

func (s *assignUserTestService) AssignUser(command *user.AssignUserCommand) (user *user.AssignUserResponse, err error) {
	s.called++
	s.command = command
	return s.returnsOnAssignUser, s.failsWith
}

var mockAssignUserService = new(assignUserTestService)

var assignUserHandler = NewAssignUserHandler(inbound.PortMap{
	inbound.AssignUser: mockAssignUserService,
}, auth.NewTestBearerAuthMiddleware())

func (*AssignUserHandler) teardownAssignUserHandler() {
	var testBearerAuth *auth.TestBearerAuthMiddleware
	testBearerAuth = assignUserHandler.auth.(*auth.TestBearerAuthMiddleware)
	defer mockAssignUserService.init()
	defer testBearerAuth.Reset()
}

func Test_should_implement_handler_for_assign_user(t *testing.T) {
	assert.NotNil(t, assignUserHandler)
	assert.Implements(t, (*handler.Handler)(nil), assignUserHandler)
}

func Test_should_panic_if_no_port_was_found_on_assign_user_handler(t *testing.T) {
	invalidPortMap := inbound.PortMap{
		inbound.PortInvalid: mockAssignUserService,
	}

	assert.Panics(t, func() {
		NewAssignUserHandler(invalidPortMap, nil)
	})
}

func Test_should_return_route_on_assign_user(t *testing.T) {
	var route = assignUserHandler.GetRoute()

	var expectedRoute = &handler.Route{
		Method: "POST",
		Path:   "/user/:userId/role",
	}

	assert.Equal(t, expectedRoute, route)
}

func Test_should_propagate_error_on_assign_user(t *testing.T) {
	defer assignUserHandler.teardownAssignUserHandler()
	var context, _ = handlerTestSetup.GetTestGinContext(t)
	context.Set("AssigneeUsername", "Fake")
	expectedError := errors.New("some error")

	test := struct {
		paramUserId          string
		requestBody          string
		expectedPortResponse error
	}{
		`some-error-id`,
		`{"Role":"Editor", "ShowId":"some show"}`,
		expectedError,
	}

	mockAssignUserService.failsWith = test.expectedPortResponse

	context.Request = httptest.NewRequest("POST", "/fake", bytes.NewBuffer([]byte(test.requestBody)))

	assignUserHandler.Handle(context)

	assert.NotEmpty(t, context.Errors)
	assert.Equal(t, expectedError, (*context.Errors[0]).Err)
}

func Test_should_call_service_on_assign_user(t *testing.T) {
	defer assignUserHandler.teardownAssignUserHandler()
	var assignUserDto *userResponseDto
	var context, recorder = handlerTestSetup.GetTestGinContext(t)

	test := struct {
		webParameterUserId   string
		webRequestBody       string
		expectedPortCommand  *user.AssignUserCommand
		expectedPortResponse *user.AssignUserResponse
		expectedWebResponse  *userResponseDto
	}{
		`some-user-id`,
		`{"showId":"some-show-id", "Role": "Editor"}`,
		&user.AssignUserCommand{
			AssigneeUsername: "User from context",
			UserId:           "some-user-id",
			ShowId:           "some-show-id",
			Role:             "Editor",
		},
		&user.AssignUserResponse{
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
		},
		&userResponseDto{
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
		},
	}

	mockAssignUserService.returnsOnAssignUser = test.expectedPortResponse

	context.Request = httptest.NewRequest("POST", "/fake", bytes.NewBuffer([]byte(test.webRequestBody)))
	context.AddParam("userId", test.webParameterUserId)
	context.Set("AssigneeUsername", "User from context")

	assignUserHandler.Handle(context)

	var err = json.Unmarshal(recorder.Body.Bytes(), &assignUserDto)

	assert.Equal(t, 1, mockAssignUserService.called)
	assert.Equal(t, test.expectedPortCommand, mockAssignUserService.command)
	assert.Nil(t, err)
	assert.Empty(t, context.Errors)
	assert.Equal(t, test.expectedWebResponse, assignUserDto)
	assert.Equal(t, http.StatusCreated, recorder.Code)
}

func Test_should_fail_if_no_assignee_user_was_set_on_assign_user(t *testing.T) {
	defer assignUserHandler.teardownAssignUserHandler()
	var expectedError = domainError.NewAuthorizationError()

	var context, recorder = handlerTestSetup.GetTestGinContext(t)

	context.Request = httptest.NewRequest("POST", "/fake", bytes.NewBuffer([]byte(`{"showId":"some-show-id", "Role": "Editor"}`)))

	assignUserHandler.Handle(context)

	assert.NotEmpty(t, context.Errors)
	assert.Equal(t, expectedError, (*context.Errors[0]).Err)
	assert.Equal(t, http.StatusForbidden, recorder.Code)
}

func Test_should_answer_forbidden_if_auth_fails_on_assign_user(t *testing.T) {
	defer assignUserHandler.teardownAssignUserHandler()
	var testBearerAuth *auth.TestBearerAuthMiddleware
	testBearerAuth = assignUserHandler.auth.(*auth.TestBearerAuthMiddleware)
	var expectedError = domainError.NewAuthorizationError()
	var someAuthError = errors.New("some error")

	var context, recorder = handlerTestSetup.GetTestGinContext(t)
	testBearerAuth.Throws(someAuthError)

	assignUserHandler.Authorize(context)

	assert.NotEmpty(t, context.Errors)
	assert.Equal(t, expectedError, (*context.Errors[0]).Err)
	assert.Equal(t, http.StatusForbidden, recorder.Code)
	assert.Equal(t, context, testBearerAuth.Context)
}

func Test_should_pass_with_valid_credentials_on_assign_user(t *testing.T) {
	defer assignUserHandler.teardownAssignUserHandler()

	var context, _ = handlerTestSetup.GetTestGinContext(t)

	assignUserHandler.Authorize(context)

	assert.Empty(t, context.Errors)
}
