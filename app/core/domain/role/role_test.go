package domainRole

import (
	"encoding/json"
	"sort"
	"testing"

	"github.com/stretchr/testify/assert"
)

var testRoles = []struct {
	role        ROLE
	expRoleName string
}{
	{ADMIN,
		"ADMIN",
	},
	{FOLLOWER,
		"FOLLOWER",
	},
	{EDITOR,
		"EDITOR",
	},
	{PRODUCER,
		"PRODUCER",
	},
	{UNKNOWN,
		"UNKNOWN",
	},
}

func Test_should_map_roles(t *testing.T) {
	for _, test := range testRoles {
		t.Run(test.expRoleName+" get Name", func(t *testing.T) {
			assert.Equal(t, test.expRoleName, test.role.Name())
		})

		t.Run(test.expRoleName+" to role", func(t *testing.T) {
			assert.Equal(t, test.role, ValueToRole(test.expRoleName))
		})
	}
}

func Test_should_marshall_roles(t *testing.T) {
	for _, test := range testRoles {
		t.Run(test.expRoleName+" get Name", func(t *testing.T) {
			marshal, err := json.Marshal(test.role)
			assert.Nil(t, err)
			assert.Equal(t, "\""+test.expRoleName+"\"", string(marshal))
		})
	}
}

func Test_should_marshall_showRole(t *testing.T) {
	expectedShowRole := ShowRole{Role: ADMIN, ShowId: "123-abc"}
	var showRole ShowRole
	marshal, err := json.Marshal(&expectedShowRole)

	assert.Nil(t, err)
	assert.Equal(t, `{"showId":"123-abc","role":"ADMIN"}`, string(marshal))

	err = json.Unmarshal(marshal, &showRole)
	assert.Nil(t, err)
	assert.Equal(t, expectedShowRole, showRole)
}

func Test_should_handle_invalid_role_value_on_unmarshall(t *testing.T) {
	var showRole ShowRole
	err := json.Unmarshal([]byte(`{"showId":"123-abc","role":"FAKE"}`), &showRole)
	assert.Nil(t, err)
	assert.Equal(t, UNKNOWN, showRole.Role)
}

func Test_should_ignore_case_on_value_to_role(t *testing.T) {
	assert.Equal(t, FOLLOWER, ValueToRole("FolLOwer"))
}

func Test_should_map_to_unknown(t *testing.T) {
	assert.Equal(t, UNKNOWN, ValueToRole("bad role name"))
}

func Test_should_sort_show_role_by_role(t *testing.T) {
	showRoles := []ShowRole{
		{ShowId: "admin", Role: ADMIN},
		{ShowId: "editor", Role: EDITOR},
		{ShowId: "producer", Role: PRODUCER},
		{ShowId: "producer", Role: PRODUCER},
		{ShowId: "follower", Role: FOLLOWER},
		{ShowId: "FOLLOWER", Role: FOLLOWER},
		{ShowId: "unknown", Role: UNKNOWN},
	}

	expectedOrder := []ShowRole{
		{ShowId: "unknown", Role: UNKNOWN},
		{ShowId: "follower", Role: FOLLOWER},
		{ShowId: "FOLLOWER", Role: FOLLOWER},
		{ShowId: "editor", Role: EDITOR},
		{ShowId: "producer", Role: PRODUCER},
		{ShowId: "producer", Role: PRODUCER},
		{ShowId: "admin", Role: ADMIN},
	}

	sort.Sort(ByRole(showRoles))

	assert.EqualValues(t, expectedOrder, showRoles)
}
