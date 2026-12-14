package domainRole

import (
	"encoding/json"
	"strings"
)

type ShowRole struct {
	ShowId string `json:"showId"`
	Role   ROLE   `json:"role"`
}
type ByRole []ShowRole

func (b ByRole) Len() int {
	return len(b)
}

func (b ByRole) Less(i, j int) bool {
	return b[i].Role < b[j].Role
}

func (b ByRole) Swap(i, j int) {
	b[i], b[j] = b[j], b[i]
}

type ROLE int

func ValueToRole(name string) ROLE {
	return valueToRole[strings.ToUpper(name)]
}

func (r ROLE) MarshalJSON() ([]byte, error) {
	return json.Marshal(r.Name())
}

func (r *ROLE) UnmarshalJSON(data []byte) (err error) {
	var roleValue string
	if err = json.Unmarshal(data, &roleValue); err != nil {
		return err
	}
	*r = ValueToRole(roleValue)
	return nil
}

var roleNames = map[ROLE]string{
	FOLLOWER: "FOLLOWER",
	PRODUCER: "PRODUCER",
	EDITOR:   "EDITOR",
	ADMIN:    "ADMIN",
	UNKNOWN:  "UNKNOWN",
}

var valueToRole = map[string]ROLE{
	"FOLLOWER": FOLLOWER,
	"PRODUCER": PRODUCER,
	"EDITOR":   EDITOR,
	"ADMIN":    ADMIN,
}

func (r ROLE) Name() string {
	return roleNames[r]
}

const (
	UNKNOWN ROLE = iota
	FOLLOWER
	EDITOR
	PRODUCER
	ADMIN
)
