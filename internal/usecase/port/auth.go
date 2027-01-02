package port

import (
	"fmt"

	"github.com/c18t/go-app-twitter-api/internal/core"
	"github.com/samber/do/v2"
)

type AuthUseCaseInputData interface{}
type AuthUseCaseOutputData interface{}

type AuthAuthorizeUseCaseInputData struct {
	AuthUseCaseInputData
	ClientID string
}
type AuthAuthorizeUseCaseOutputData struct {
	AuthUseCaseOutputData
	Message string
}
type AuthAuthorizeUseCase interface {
	core.UseCase
	Handle(input *AuthAuthorizeUseCaseInputData)
}

type AuthUseCaseBus interface {
	Handle(input AuthUseCaseInputData)
}
type authUseCaseBus struct {
	authorize AuthAuthorizeUseCase `do:""`
}

func NewAuthUseCaseBus(i do.Injector) (AuthUseCaseBus, error) {
	return &authUseCaseBus{
		authorize: do.MustInvoke[AuthAuthorizeUseCase](i),
	}, nil
}

func (bus *authUseCaseBus) Handle(input AuthUseCaseInputData) {
	switch data := input.(type) {
	case *AuthAuthorizeUseCaseInputData:
		bus.authorize.Handle(data)
	default:
		panic(fmt.Errorf("handler for '%T' is not implemented", data))
	}
}
