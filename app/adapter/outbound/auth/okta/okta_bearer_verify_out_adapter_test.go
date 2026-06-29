package okta

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_should_create_validator_token_function(t *testing.T) {
	validatorFunction, err := NewOktaValidatorService("issuerUrl", "foo", "bar")
	assert.NoError(t, err)
	assert.NotNil(t, validatorFunction)
}

func TestCustomClaimsUnmarshalJSON(t *testing.T) {
	tests := []struct {
		name      string
		claimName string
		data      string
		username  string
		wantError bool
	}{
		{
			name:      "configured namespaced claim",
			claimName: "https://example.com/username",
			data:      `{"https://example.com/username":"alice","sub":"123"}`,
			username:  "alice",
		},
		{
			name:      "different configured claim",
			claimName: "preferred_username",
			data:      `{"preferred_username":"bob","https://example.com/username":"alice"}`,
			username:  "bob",
		},
		{
			name:      "missing configured claim",
			claimName: "preferred_username",
			data:      `{"https://example.com/username":"alice"}`,
			wantError: true,
		},
		{
			name:      "non-string username",
			claimName: "username",
			data:      `{"username":42}`,
			wantError: true,
		},
		{
			name:      "null username",
			claimName: "username",
			data:      `{"username":null}`,
			wantError: true,
		},
		{
			name:      "invalid JSON",
			claimName: "username",
			data:      `{"username":`,
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			claims := &CustomClaims{claimName: tt.claimName}
			err := claims.UnmarshalJSON([]byte(tt.data))
			if tt.wantError {
				assert.Error(t, err)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, tt.username, claims.Username)
		})
	}

	t.Run("called by JSON decoder", func(t *testing.T) {
		claims := &CustomClaims{claimName: "username"}
		err := json.Unmarshal([]byte(`{"username":"alice"}`), claims)
		assert.NoError(t, err)
		assert.Equal(t, "alice", claims.Username)
	})
}

func TestCustomClaimsValidate(t *testing.T) {
	tests := []struct {
		name      string
		username  string
		wantError bool
	}{
		{name: "valid username", username: "alice"},
		{name: "username with surrounding whitespace", username: " alice "},
		{name: "empty username", wantError: true},
		{name: "whitespace-only username", username: " \t\n", wantError: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			claims := &CustomClaims{Username: tt.username}
			err := claims.Validate(context.Background())
			if tt.wantError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
