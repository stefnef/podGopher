package auth

type GetAssigneeUsernameFunction func(claims interface{}) (string, error)
