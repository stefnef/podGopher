package episode

import (
	"errors"
	domainError "podGopher/core/domain/error"
	"podGopher/core/domain/model"
	onGetEpisode "podGopher/core/port/inbound/episode"
	"testing"

	"github.com/stretchr/testify/assert"
)

var getEpisodeService = NewGetEpisodeService(mockGetShowAdapter, mockSaveAndGetEpisodeAdapter)

func Test_should_implement_GetEpisodeInPort(t *testing.T) {
	assert.NotNil(t, getEpisodeService)
	assert.Implements(t, (*onGetEpisode.GetEpisodePort)(nil), getEpisodeService)
}

func Test_should_throw_error_if_show_does_not_exist_on_get_episode(t *testing.T) {
	defer initAdapter(t)
	command := &onGetEpisode.GetEpisodeCommand{
		EpisodeId: "some-episode-id",
		ShowId:    "i-do-not-exist",
	}

	mockGetShowAdapter.ReturnsOnGetOrNilShow["i-do-not-exist"] = nil

	result, err := getEpisodeService.GetEpisode(command)

	assert.Nil(t, result)
	assert.NotNil(t, err)
	assert.Equal(t, domainError.NewShowNotFoundError("i-do-not-exist"), err)
	assert.Equal(t, 0, mockSaveAndGetEpisodeAdapter.calledGet)
}

func Test_should_propagate_errors_from_adapter_on_get(t *testing.T) {
	defer initAdapter(t)

	expectedError := errors.New("some error")
	expectedShow := &model.Show{Id: "mocked-show-id"}
	mockGetShowAdapter.ReturnsOnGetOrNilShow["some-show-id"] = expectedShow
	mockSaveAndGetEpisodeAdapter.withErrorOnGetEpisodeOrNil = expectedError

	foundEpisode, err := getEpisodeService.GetEpisode(&onGetEpisode.GetEpisodeCommand{EpisodeId: "id-with-error", ShowId: "some-show-id"})

	assert.Nil(t, foundEpisode)
	assert.NotNil(t, err)
	assert.Equal(t, expectedError, err)
	assert.Equal(t, 1, mockSaveAndGetEpisodeAdapter.calledGet)
}

func Test_should_return_not_found_if_episode_was_not_found_on_get(t *testing.T) {
	defer initAdapter(t)

	expectedShow := &model.Show{Id: "mocked-show-id"}
	mockGetShowAdapter.ReturnsOnGetOrNilShow["some-show-id"] = expectedShow

	foundShow, err := getEpisodeService.GetEpisode(&onGetEpisode.GetEpisodeCommand{EpisodeId: "id-with-error", ShowId: "some-show-id"})

	assert.Nil(t, foundShow)
	assert.NotNil(t, err)
	assert.Equal(t, domainError.NewEpisodeNotFoundError("id-with-error"), err)
	assert.Equal(t, 1, mockSaveAndGetEpisodeAdapter.calledGet)
}

func Test_should_return_not_found_if_show_does_not_belong_to_episode_on_get(t *testing.T) {
	defer initAdapter(t)

	expectedShow := &model.Show{Id: "mocked-show-id"}
	mockGetShowAdapter.ReturnsOnGetOrNilShow["some-show-id"] = expectedShow
	mockSaveAndGetEpisodeAdapter.returnsOnGetEpisodeOrNil["episode-id"] = &model.Episode{ShowId: "other-show-id"}

	foundShow, err := getEpisodeService.GetEpisode(&onGetEpisode.GetEpisodeCommand{EpisodeId: "episode-id", ShowId: "some-show-id"})

	assert.Nil(t, foundShow)
	assert.NotNil(t, err)
	assert.Equal(t, domainError.NewEpisodeNotFoundError("episode-id"), err)
	assert.Equal(t, 1, mockSaveAndGetEpisodeAdapter.calledGet)
}

func Test_retrieve_episode_from_repository_on_get(t *testing.T) {
	defer initAdapter(t)

	expectedEpisode := &model.Episode{
		Id:     "some-id",
		ShowId: "some-show-id",
		Title:  "some title",
	}
	expectedEpisodeResponse := &onGetEpisode.GetEpisodeResponse{
		Id:     "some-id",
		ShowId: "some-show-id",
		Title:  "some title",
	}
	expectedShow := &model.Show{Id: "mocked-show-id"}
	mockGetShowAdapter.ReturnsOnGetOrNilShow["some-show-id"] = expectedShow
	mockSaveAndGetEpisodeAdapter.returnsOnGetEpisodeOrNil["some-id"] = expectedEpisode

	foundEpisode, err := getEpisodeService.GetEpisode(&onGetEpisode.GetEpisodeCommand{EpisodeId: "some-id", ShowId: "some-show-id"})

	assert.Nil(t, err)
	assert.NotNil(t, foundEpisode)
	assert.Equal(t, expectedEpisodeResponse, foundEpisode)
	assert.Equal(t, 1, mockSaveAndGetEpisodeAdapter.calledGet)
}
