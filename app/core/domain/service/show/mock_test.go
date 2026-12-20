package show

import (
	"podGopher/core/domain/model"
	onCreateShow "podGopher/core/port/inbound/show"
)

type getUserTestAdapter struct {
	calledGetUserByUsernameOrNil    int
	returnsOnGetUserByUsernameOrNil map[string]*model.User
	errorsOnGetUserByUsernameOrNil  map[string]error
}

func newGetUserTestAdapter() *getUserTestAdapter {
	adapter := &getUserTestAdapter{}
	adapter.init()
	return adapter
}

func (adapter *getUserTestAdapter) init() {
	adapter.calledGetUserByUsernameOrNil = 0
	adapter.returnsOnGetUserByUsernameOrNil = make(map[string]*model.User)
	adapter.errorsOnGetUserByUsernameOrNil = make(map[string]error)
}

func (adapter *getUserTestAdapter) GetUserByIdOrNil(string) (*model.User, error) {
	return nil, nil
}

func (adapter *getUserTestAdapter) GetUserByUsernameOrNil(username string) (*model.User, error) {
	adapter.calledGetUserByUsernameOrNil++
	return adapter.returnsOnGetUserByUsernameOrNil[username], adapter.errorsOnGetUserByUsernameOrNil[username]
}

type saveAndGetShowTestAdapter struct {
	calledSave                   int
	onSave                       map[string]*model.Show
	returnsOnExistsByTitleOrSlug map[string]bool
	withErrorOnSaveShow          error
}

func newSaveAndGetShowTestAdapter() *saveAndGetShowTestAdapter {
	adapter := &saveAndGetShowTestAdapter{}
	adapter.init()
	return adapter
}

func newTestCreateShowCommand(title string) *onCreateShow.CreateShowCommand {
	show := &onCreateShow.CreateShowCommand{
		Title: title,
		Slug:  title + "-Slug",
	}
	return show
}

func newGetShowTestAdapter() *getShowTestAdapter {
	adapter := &getShowTestAdapter{}
	adapter.init()
	return adapter
}
func (a *getShowTestAdapter) init() {
	a.called = 0
	a.returnsOnGetOrNilShow = make(map[string]*model.Show)
	a.withErrorOnGetOrNilShow = nil
}

func (adapter *saveAndGetShowTestAdapter) SaveShow(show *model.Show) error {
	adapter.calledSave++
	adapter.onSave["show"] = show
	return adapter.withErrorOnSaveShow
}

func (adapter *saveAndGetShowTestAdapter) init() {
	adapter.calledSave = 0
	adapter.onSave = make(map[string]*model.Show)
	adapter.returnsOnExistsByTitleOrSlug = make(map[string]bool)
	adapter.withErrorOnSaveShow = nil
}

func (adapter *saveAndGetShowTestAdapter) everyExistsByTitleOrSlugReturns(title string, slug string, returnValue bool) {
	adapter.returnsOnExistsByTitleOrSlug[title+slug] = returnValue
}

func (adapter *saveAndGetShowTestAdapter) ExistsByTitleOrSlug(title string, slug string) bool {
	return adapter.returnsOnExistsByTitleOrSlug[title+slug]
}

type getShowTestAdapter struct {
	called int

	returnsOnGetOrNilShow   map[string]*model.Show
	withErrorOnGetOrNilShow error

	returnsOnGetAllShows   []*model.Show
	withErrorOnGetALlShows error
}

func (a *getShowTestAdapter) GetShowOrNil(id string) (*model.Show, error) {
	a.called++
	show := a.returnsOnGetOrNilShow[id]
	return show, a.withErrorOnGetOrNilShow
}

func (a *getShowTestAdapter) GetAllShows() ([]*model.Show, error) {
	a.called++
	show := a.returnsOnGetAllShows
	return show, a.withErrorOnGetALlShows
}

func initAdapter() {
	mockGetShowAdapter.init()
	mockSaveAndGetShowAdapter.init()
	mockGetUserAdapter.init()
}

var mockGetShowAdapter = newGetShowTestAdapter()

var mockSaveAndGetShowAdapter = newSaveAndGetShowTestAdapter()

var mockGetUserAdapter = newGetUserTestAdapter()
