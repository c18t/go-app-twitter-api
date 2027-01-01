package port

import (
	"fmt"

	"github.com/c18t/go-app-twitter-api/internal/core"
	"github.com/samber/do/v2"
)

type RootUseCaseInputData interface{}
type RootUseCaseOutputData interface{}

type RootVersionUseCaseInputData struct {
	RootUseCaseInputData
	Version string
}
type RootVersionUseCaseOutputData struct {
	RootUseCaseOutputData
	Message string
}
type RootVersionUseCase interface {
	core.UseCase
	Handle(input *RootVersionUseCaseInputData)
}

type RootUseCaseBus interface {
	Handle(input RootUseCaseInputData)
}
type rootUseCaseBus struct {
	version RootVersionUseCase `do:""`
}

func NewRootUseCaseBus(i do.Injector) (RootUseCaseBus, error) {
	return &rootUseCaseBus{
		version: do.MustInvoke[RootVersionUseCase](i),
	}, nil
}

func (bus *rootUseCaseBus) Handle(input RootUseCaseInputData) {
	switch data := input.(type) {
	case *RootVersionUseCaseInputData:
		bus.version.Handle(data)
	default:
		panic(fmt.Errorf("handler for '%T' is not implemented", data))
	}
}
