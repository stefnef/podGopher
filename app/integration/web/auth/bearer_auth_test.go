package auth

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func createTestContext() *gin.Context {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(w)
	ctx.Request = &http.Request{
		Header: make(http.Header),
	}
	return ctx
}

var someGetAssigneeUsernameFunction = func(claims interface{}) (string, error) {
	return claims.([]string)[0], nil
}

var someGetAssigneeUsernameFunctionWithError = func(claims interface{}) (string, error) {
	return "", errors.New("error get assignee username")
}

var someValidateTokenFunction = func(ctx context.Context, tokenString string) (interface{}, error) {
	return []string{"username_" + tokenString}, nil
}

var someValidateTokenFunctionWithError = func(ctx context.Context, tokenString string) (interface{}, error) {
	return []string{}, errors.New("error ValidateTokenFunction")
}

func Test_should_create(t *testing.T) {
	bearerAuth := NewBearerAuthMiddleware(someValidateTokenFunction, someGetAssigneeUsernameFunction)
	assert.NotNil(t, bearerAuth)
}

func Test_should_throw_error_for_invalid_header_on_Verify(t *testing.T) {
	tests := []struct {
		name    string
		header  string
		wantErr error
	}{
		{
			name:    "no authorization header",
			header:  "",
			wantErr: errors.New("no authorization header given"),
		},
		{
			name:    "no bearer",
			header:  "Foo",
			wantErr: errors.New("authorization header format must be Bearer {token}"),
		},
		{
			name:    "missing token",
			header:  "Bearer",
			wantErr: errors.New("authorization header format must be Bearer {token}"),
		},
		{
			name:    "empty token",
			header:  "Bearer  ",
			wantErr: errors.New("authorization header format must be Bearer {token}"),
		},
		{
			name:    "no error",
			header:  "Bearer some-token",
			wantErr: nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t1 *testing.T) {
			ctx := createTestContext()

			if tt.header != "" {
				ctx.Request.Header.Set("Authorization", tt.header)
			}
			bearerAuth := NewBearerAuthMiddleware(someValidateTokenFunction, someGetAssigneeUsernameFunction)

			assert.Equal(t1, tt.wantErr, bearerAuth.VerifyAndGetUsername(ctx))
		})
	}
}

func Test_should_propagate_error_from_verifier(t *testing.T) {
	expectedError := errors.New("error ValidateTokenFunction")
	ctx := createTestContext()
	ctx.Request.Header.Set("Authorization", "Bearer some-token")

	bearerAuth := NewBearerAuthMiddleware(someValidateTokenFunctionWithError, someGetAssigneeUsernameFunction)

	err := bearerAuth.VerifyAndGetUsername(ctx)
	_, exists := ctx.Get("AssigneeUsername")

	assert.Equal(t, expectedError, err)
	assert.False(t, exists)

}

func Test_should_verify_with_bearer_token(t *testing.T) {
	ctx := createTestContext()
	ctx.Request.Header.Set("Authorization", "Bearer some-token")

	bearerAuth := NewBearerAuthMiddleware(someValidateTokenFunction, someGetAssigneeUsernameFunction)

	err := bearerAuth.VerifyAndGetUsername(ctx)
	username, exists := ctx.Get("AssigneeUsername")

	assert.Nil(t, err)
	assert.True(t, exists)
	assert.Equal(t, "username_some-token", username)
}

func Test_should_throw_error_if_getAssigneeUsername_fails_on_verify(t *testing.T) {
	ctx := createTestContext()
	ctx.Request.Header.Set("Authorization", "Bearer some-token")

	bearerAuth := NewBearerAuthMiddleware(someValidateTokenFunction, someGetAssigneeUsernameFunctionWithError)

	err := bearerAuth.VerifyAndGetUsername(ctx)
	_, exists := ctx.Get("AssigneeUsername")

	assert.Equal(t, errors.New("error get assignee username"), err)
	assert.False(t, exists)
}
