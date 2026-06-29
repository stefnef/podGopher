package auth

import (
	"errors"
	"strings"

	"github.com/gin-gonic/gin"
)

type BearerAuth interface {
	VerifyAndGetUsername(ctx *gin.Context) error
}

type BearerAuthMiddleware struct {
	validateTokenFunction       ValidateTokenFunc
	getAssigneeUsernameFunction GetAssigneeUsernameFunction
}

func NewBearerAuthMiddleware(validateTokenFunction ValidateTokenFunc, getAssigneeUsernameFunction GetAssigneeUsernameFunction) BearerAuth {
	return &BearerAuthMiddleware{
		validateTokenFunction:       validateTokenFunction,
		getAssigneeUsernameFunction: getAssigneeUsernameFunction,
	}
}

func (b *BearerAuthMiddleware) VerifyAndGetUsername(ctx *gin.Context) error {
	headerAuthorization := ctx.GetHeader("Authorization")
	if headerAuthorization == "" {
		return errors.New("no authorization header given")
	}

	parts := strings.SplitN(headerAuthorization, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "bearer") || strings.TrimSpace(parts[1]) == "" {
		return errors.New("authorization header format must be Bearer {token}")
	}

	token := strings.TrimSpace(parts[1])
	claims, err := b.validateTokenFunction(ctx, token)
	if err != nil {
		return err
	}
	username, err := b.getAssigneeUsernameFunction(claims)
	if err != nil {
		return err
	}

	ctx.Set("AssigneeUsername", username)

	return nil
}
