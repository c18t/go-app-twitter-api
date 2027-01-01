package interactor

import (
	"errors"
	"runtime/debug"

	"github.com/c18t/go-app-twitter-api/internal/adapter/presenter"
	"github.com/c18t/go-app-twitter-api/internal/usecase/port"
	"github.com/samber/do/v2"
)

var errUnknownVersion = errors.New("version is unknown: the binary has neither an ldflags version nor module build info")

type rootVersionInteractor struct {
	presenter presenter.RootVersionPresenter `do:""`
}

func NewRootVersionInteractor(i do.Injector) (port.RootVersionUseCase, error) {
	return &rootVersionInteractor{
		presenter: do.MustInvoke[presenter.RootVersionPresenter](i),
	}, nil
}

func (u *rootVersionInteractor) Handle(input *port.RootVersionUseCaseInputData) {
	version := input.Version
	if version == "" {
		// Built with `go install`, which records the module version instead of ldflags.
		info, ok := debug.ReadBuildInfo()
		if !ok || info.Main.Version == "" {
			u.presenter.Suspend(errUnknownVersion)
			return
		}
		version = info.Main.Version
	}
	u.presenter.Complete(&port.RootVersionUseCaseOutputData{Message: version})
}
