package show

import (
	"net/http"
	domainError "podGopher/core/domain/error"
	"podGopher/core/port/inbound"
	"podGopher/core/port/inbound/show"
	"podGopher/integration/web/auth"
	"podGopher/integration/web/handler"

	"github.com/gin-gonic/gin"
)

type CreateShowHandler struct {
	route *handler.Route
	port  show.CreateShowPort
	auth  auth.BearerAuth
}

func (h *CreateShowHandler) Authorize(context *gin.Context) {
	if err := h.auth.VerifyAndGetUsername(context); err != nil {
		_ = context.AbortWithError(http.StatusForbidden, domainError.NewAuthorizationError())
	}
}

type CreateShowRequestDto struct {
	Title string `json:"title" binding:"required"`
	Slug  string `json:"slug" binding:"required"`
}

type showResponseDto struct {
	Id       string   `json:"id" binding:"required"`
	Title    string   `json:"title" binding:"required"`
	Slug     string   `json:"slug" binding:"required"`
	Episodes []string `json:"episodes" binding:"required"`
}

func (h *CreateShowHandler) GetRoute() *handler.Route {
	return h.route
}

func NewCreateShowHandler(portMap inbound.PortMap, bearerAuth auth.BearerAuth) *CreateShowHandler {
	return &CreateShowHandler{
		route: &handler.Route{
			Method: http.MethodPost,
			Path:   "/show",
		},
		port: portMap[inbound.CreateShow].(show.CreateShowPort),
		auth: bearerAuth,
	}
}

func (h *CreateShowHandler) Handle(context *gin.Context) {
	usernameValue, exists := context.Get("AssigneeUsername")
	username, isString := usernameValue.(string)
	if !exists || !isString || username == "" {
		_ = context.AbortWithError(http.StatusForbidden, domainError.NewAuthorizationError())
		return
	}

	var request *CreateShowRequestDto
	if err := context.BindJSON(&request); err != nil {
		context.Abort()
		return
	}

	h.handleCreateShow(context, request)
}

func (h *CreateShowHandler) handleCreateShow(context *gin.Context, request *CreateShowRequestDto) {
	username, _ := context.Get("AssigneeUsername")
	if createdShow, err := h.port.CreateShow(&show.CreateShowCommand{Title: request.Title, Slug: request.Slug, Username: username.(string)}); err != nil {
		_ = context.Error(err)
	} else {
		responseDto := showResponseDto{Id: createdShow.Id, Title: createdShow.Title, Slug: createdShow.Slug}
		context.JSON(http.StatusCreated, responseDto)
	}
}
