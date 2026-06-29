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

type AssignUserHandler struct {
	route *handler.Route
	port  user.AssignUserPort
	auth  auth.BearerAuth
}

func (h *AssignUserHandler) Authorize(context *gin.Context) {
	if err := h.auth.VerifyAndGetUsername(context); err != nil {
		_ = context.AbortWithError(http.StatusForbidden, domainError.NewAuthorizationError())
	}
}

type AssignUserRequestDto struct {
	ShowId string `json:"showId" binding:"required"`
	Role   string `json:"role" binding:"required"`
}

func (h *AssignUserHandler) GetRoute() *handler.Route {
	return h.route
}

func NewAssignUserHandler(portMap inbound.PortMap, auth auth.BearerAuth) *AssignUserHandler {
	return &AssignUserHandler{
		route: &handler.Route{
			Method: http.MethodPost,
			Path:   "/user/:userId/role",
		},
		port: portMap[inbound.AssignUser].(user.AssignUserPort),
		auth: auth,
	}
}

func (h *AssignUserHandler) Handle(context *gin.Context) {
	var request *AssignUserRequestDto
	if err := context.BindJSON(&request); err != nil {
		context.Abort()
		return
	}

	h.handleAssignUser(context, request)
}

func (h *AssignUserHandler) handleAssignUser(context *gin.Context, request *AssignUserRequestDto) {
	var assigneeUsername, exists = context.Get("AssigneeUsername")
	if !exists {
		_ = context.AbortWithError(http.StatusForbidden, domainError.NewAuthorizationError())
		return
	}
	assignUserCommand := &user.AssignUserCommand{AssigneeUsername: assigneeUsername.(string), UserId: context.Param("userId"), ShowId: request.ShowId, Role: request.Role}
	if assignUser, err := h.port.AssignUser(assignUserCommand); err != nil {
		_ = context.Error(err)
	} else {
		responseDto := userResponseDto{Id: assignUser.Id, Username: assignUser.Username, ShowRoles: assignUser.ShowRoles}
		context.JSON(http.StatusCreated, responseDto)
	}
}
