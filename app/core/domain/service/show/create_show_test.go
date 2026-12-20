package show

import (
	"errors"
	domainError "podGopher/core/domain/error"
	"podGopher/core/domain/model"
	onCreateShow "podGopher/core/port/inbound/show"
	"testing"

	"github.com/stretchr/testify/assert"
)

var createShowService = NewCreateShowService(mockSaveAndGetShowAdapter, mockGetUserAdapter)

func Test_should_implement_CreateShowInPort(t *testing.T) {
	assert.NotNil(t, createShowService)
	assert.Implements(t, (*onCreateShow.CreateShowPort)(nil), createShowService)
}

func Test_should_save_a_new_show(t *testing.T) {
	defer initAdapter()

	mockGetUserAdapter.returnsOnGetUserByUsernameOrNil["admin"] = &model.User{Username: "admin", IsAdmin: true}
	mockSaveAndGetShowAdapter.everyExistsByTitleOrSlugReturns("Test", "Test-Slug", false)
	createShowCommand := newTestCreateShowCommand("Test")
	createShowCommand.Username = "admin"

	result, err := createShowService.CreateShow(createShowCommand)

	savedShow := mockSaveAndGetShowAdapter.onSave["show"]

	expectedSavedShow := &model.Show{
		Id:    savedShow.Id,
		Title: "Test",
		Slug:  "Test-Slug",
	}
	assert.NotNil(t, savedShow)
	assert.Equal(t, 1, mockSaveAndGetShowAdapter.calledSave)
	assert.Equal(t, expectedSavedShow, savedShow)
	assert.NotEmpty(t, savedShow.Id)

	assert.Nil(t, err)
	assert.NotNil(t, result)
	assert.IsType(t, (*onCreateShow.CreateShowResponse)(nil), result)

	expectedCreatedShow := &onCreateShow.CreateShowResponse{Id: savedShow.Id, Title: "Test", Slug: "Test-Slug"}
	assert.Equal(t, expectedCreatedShow, result)
}

func Test_should_throw_error_if_show_with_name_already_exists(t *testing.T) {
	defer initAdapter()

	mockGetUserAdapter.returnsOnGetUserByUsernameOrNil["admin"] = &model.User{Username: "admin", IsAdmin: true}
	mockSaveAndGetShowAdapter.everyExistsByTitleOrSlugReturns("Test", "Test-Slug", true)

	show := newTestCreateShowCommand("Test")
	show.Username = "admin"
	result, err := createShowService.CreateShow(show)

	assert.Nil(t, result)
	assert.NotNil(t, err)
	assert.Equal(t, domainError.NewShowAlreadyExistsError("Test"), err)
	assert.Equal(t, 0, mockSaveAndGetShowAdapter.calledSave)
}

func Test_should_propagate_errors_from_adapter_on_create_show(t *testing.T) {
	defer initAdapter()

	expectedError := errors.New("some error")
	mockSaveAndGetShowAdapter.withErrorOnSaveShow = expectedError
	mockGetUserAdapter.returnsOnGetUserByUsernameOrNil["admin"] = &model.User{Username: "admin", IsAdmin: true}

	show := newTestCreateShowCommand("Fake")
	show.Username = "admin"
	result, err := createShowService.CreateShow(show)

	assert.Nil(t, result)
	assert.NotNil(t, err)
	assert.Equal(t, expectedError, err)
	assert.Equal(t, 1, mockSaveAndGetShowAdapter.calledSave)
}

func Test_should_reject_non_admin_user_without_saving_show(t *testing.T) {
	defer initAdapter()

	mockGetUserAdapter.returnsOnGetUserByUsernameOrNil["user"] = &model.User{Username: "user", IsAdmin: false}
	command := newTestCreateShowCommand("Test")
	command.Username = "user"

	result, err := createShowService.CreateShow(command)

	assert.Nil(t, result)
	assert.Equal(t, domainError.NewAuthorizationError(), err)
	assert.Equal(t, 0, mockSaveAndGetShowAdapter.calledSave)
}

func Test_should_reject_missing_username_without_saving_show(t *testing.T) {
	defer initAdapter()

	command := newTestCreateShowCommand("Test")

	result, err := createShowService.CreateShow(command)

	assert.Nil(t, result)
	assert.Equal(t, domainError.NewAuthorizationError(), err)
	assert.Equal(t, 0, mockGetUserAdapter.calledGetUserByUsernameOrNil)
	assert.Equal(t, 0, mockSaveAndGetShowAdapter.calledSave)
}

func Test_should_reject_unknown_user_without_saving_show(t *testing.T) {
	defer initAdapter()

	command := newTestCreateShowCommand("Test")
	command.Username = "unknown"

	result, err := createShowService.CreateShow(command)

	assert.Nil(t, result)
	assert.Equal(t, domainError.NewAuthorizationError(), err)
	assert.Equal(t, 1, mockGetUserAdapter.calledGetUserByUsernameOrNil)
	assert.Equal(t, 0, mockSaveAndGetShowAdapter.calledSave)
}

func Test_should_reject_user_lookup_error_without_saving_show(t *testing.T) {
	defer initAdapter()

	mockGetUserAdapter.errorsOnGetUserByUsernameOrNil["admin"] = errors.New("lookup failed")
	command := newTestCreateShowCommand("Test")
	command.Username = "admin"

	result, err := createShowService.CreateShow(command)

	assert.Nil(t, result)
	assert.Equal(t, domainError.NewAuthorizationError(), err)
	assert.Equal(t, 0, mockSaveAndGetShowAdapter.calledSave)
}
