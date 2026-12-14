package user

import (
	"net/http"
	domainError "podGopher/core/domain/error"
	"podGopher/core/port/inbound"
	"podGopher/core/port/inbound/user"
	"podGopher/integration/web/auth"
	"podGopher/integration/web/handler"

	"github.com/gin-gonic/gin"
)

type CreateUserHandler struct {
	route     *handler.Route
	port      user.CreateUserPort
	adminAuth auth.AdminAuth
}

func (h *CreateUserHandler) Authorize(context *gin.Context) {
	username, password, ok := context.Request.BasicAuth()
	if !ok || !h.adminAuth.IsValid(username, password) {
		_ = context.AbortWithError(http.StatusForbidden, domainError.NewAuthorizationError())
	}
}

type CreateUserRequestDto struct {
	Username string `json:"username" binding:"required,min=1,max=256"`
	Email    string `json:"email" binding:"required,min=1"`
	Password string `json:"password" binding:"required,min=1,max=256"`
	IsAdmin  *bool  `json:"isAdmin" binding:"required"`
}

func (h *CreateUserHandler) GetRoute() *handler.Route {
	return h.route
}

func NewCreateUserHandler(portMap inbound.PortMap, adminAuth auth.AdminAuth) *CreateUserHandler {
	return &CreateUserHandler{
		route: &handler.Route{
			Method: http.MethodPost,
			Path:   "/user",
		},
		port:      portMap[inbound.CreateUser].(user.CreateUserPort),
		adminAuth: adminAuth,
	}
}

func (h *CreateUserHandler) Handle(context *gin.Context) {
	var request CreateUserRequestDto
	if err := context.BindJSON(&request); err != nil {
		context.Abort()
		return
	}

	h.handleCreateUser(context, &request)
}

func (h *CreateUserHandler) handleCreateUser(context *gin.Context, request *CreateUserRequestDto) {
	createUserCommand := &user.CreateUserCommand{Username: request.Username, Email: request.Email, Password: request.Password, IsAdmin: *request.IsAdmin}
	if createdUser, err := h.port.CreateUser(createUserCommand); err != nil {
		_ = context.Error(err)
	} else {
		responseDto := userResponseDto{Id: createdUser.Id, Username: createdUser.Username, ShowRoles: createdUser.ShowRoles, IsAdmin: createdUser.IsAdmin}
		context.JSON(http.StatusCreated, responseDto)
	}
}
