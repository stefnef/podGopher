package auth

import (
	"github.com/gin-gonic/gin"
)

func NewTestBearerAuthMiddleware() *TestBearerAuthMiddleware {
	gin.SetMode(gin.DebugMode)
	return new(TestBearerAuthMiddleware)
}

type TestBearerAuthMiddleware struct {
	throwError error
	Context    *gin.Context
}

func (t *TestBearerAuthMiddleware) VerifyAndGetUsername(c *gin.Context) error {
	t.Context = c
	return t.throwError
}

func (t *TestBearerAuthMiddleware) Reset() {
	t.throwError = nil
	t.Context = nil
}

func (t *TestBearerAuthMiddleware) Throws(err error) *TestBearerAuthMiddleware {
	t.throwError = err
	return t
}
