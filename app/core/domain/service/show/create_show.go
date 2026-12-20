package show

import (
	domainError "podGopher/core/domain/error"
	"podGopher/core/domain/model"
	onCreateShow "podGopher/core/port/inbound/show"
	forSaveShow "podGopher/core/port/outbound/show"
	forGetUser "podGopher/core/port/outbound/user"

	"github.com/google/uuid"
)

type CreateShowService struct {
	saveShowPort forSaveShow.SaveShowPort
	getUserPort  forGetUser.GetUserPort
}

func NewCreateShowService(repository forSaveShow.SaveShowPort, userRepository forGetUser.GetUserPort) *CreateShowService {
	return &CreateShowService{
		saveShowPort: repository,
		getUserPort:  userRepository,
	}
}

func (service *CreateShowService) CreateShow(command *onCreateShow.CreateShowCommand) (*onCreateShow.CreateShowResponse, error) {
	if command.Username == "" {
		return nil, domainError.NewAuthorizationError()
	}
	user, err := service.getUserPort.GetUserByUsernameOrNil(command.Username)
	if err != nil || user == nil || !user.IsAdmin {
		return nil, domainError.NewAuthorizationError()
	}

	if exists := service.saveShowPort.ExistsByTitleOrSlug(command.Title, command.Slug); exists != false {
		return nil, domainError.NewShowAlreadyExistsError(command.Title)
	}
	id := uuid.NewString()
	show := &model.Show{Id: id, Title: command.Title, Slug: command.Slug}
	err = service.saveShowPort.SaveShow(show)
	if err != nil {
		return nil, err
	}
	return &onCreateShow.CreateShowResponse{Id: show.Id, Title: show.Title, Slug: show.Slug}, nil
}
