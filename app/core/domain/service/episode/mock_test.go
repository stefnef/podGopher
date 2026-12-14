package episode

import (
	"podGopher/adapter/outbound/repository/mock"
	"podGopher/core/domain/model"
	onCreateEpisode "podGopher/core/port/inbound/episode"
	"testing"
)

type saveAndGetEpisodeTestAdapter struct {
	calledGet                  int
	calledSave                 int
	onSaveCalledWith           *model.Episode
	returnsOnExistsByTitle     map[string]bool
	withErrorOnSaveEpisode     error
	withErrorOnGetEpisodeOrNil error
	returnsOnGetEpisodeOrNil   map[string]*model.Episode
}

func newSaveAndGetEpisodeTestAdapter() *saveAndGetEpisodeTestAdapter {
	adapter := &saveAndGetEpisodeTestAdapter{}
	adapter.init()
	return adapter
}

func newTestCreateEpisodeCommand(title string) *onCreateEpisode.CreateEpisodeCommand {
	episode := &onCreateEpisode.CreateEpisodeCommand{
		ShowId: "test-show-id",
		Title:  title,
	}
	return episode
}

func (adapter *saveAndGetEpisodeTestAdapter) SaveEpisode(episode *model.Episode) error {
	adapter.calledSave++
	adapter.onSaveCalledWith = episode
	return adapter.withErrorOnSaveEpisode
}

func (adapter *saveAndGetEpisodeTestAdapter) init() {
	adapter.calledGet = 0
	adapter.calledSave = 0
	adapter.onSaveCalledWith = nil
	adapter.returnsOnExistsByTitle = make(map[string]bool)
	adapter.returnsOnGetEpisodeOrNil = make(map[string]*model.Episode)
	adapter.withErrorOnSaveEpisode = nil
	adapter.withErrorOnGetEpisodeOrNil = nil
}

func (adapter *saveAndGetEpisodeTestAdapter) everyExistsByTitleReturns(title string, returnValue bool) {
	adapter.returnsOnExistsByTitle[title] = returnValue
}

func (adapter *saveAndGetEpisodeTestAdapter) ExistsByTitle(title string) bool {
	return adapter.returnsOnExistsByTitle[title]
}

func (adapter *saveAndGetEpisodeTestAdapter) GetEpisodeOrNil(id string) (*model.Episode, error) {
	adapter.calledGet++
	return adapter.returnsOnGetEpisodeOrNil[id], adapter.withErrorOnGetEpisodeOrNil
}

func initAdapter(t *testing.T) {
	mockGetShowAdapter.Init(t)
	mockSaveAndGetEpisodeAdapter.init()
}

var mockSaveAndGetEpisodeAdapter = newSaveAndGetEpisodeTestAdapter()
var mockGetShowAdapter = mock.NewGetShowTestAdapter(nil)
