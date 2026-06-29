package user

import domainRole "podGopher/core/domain/role"

type userResponseDto struct {
	Id        string                `json:"id" binding:"required"`
	Username  string                `json:"username" binding:"required"`
	ShowRoles []domainRole.ShowRole `json:"showRoles" binding:"required"`
	IsAdmin   bool                  `json:"isAdmin" binding:"required"`
}
