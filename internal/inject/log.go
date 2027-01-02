package inject

import (
	"time"

	"github.com/c18t/go-app-twitter-api/internal/adapter/controller"
	"github.com/c18t/go-app-twitter-api/internal/adapter/presenter"
	"github.com/c18t/go-app-twitter-api/internal/core"
	"github.com/c18t/go-app-twitter-api/internal/usecase/interactor"
	"github.com/c18t/go-app-twitter-api/internal/usecase/port"
	"github.com/samber/do/v2"
)

var InjectorLog = AddLogProvider()

func AddLogProvider() *do.RootScope {
	var i = Injector.Clone()

	// core
	do.ProvideValue[core.Clock](i, time.Now)

	// adapter/controller
	do.Provide(i, controller.NewLogController)

	// usecase/port
	do.Provide(i, port.NewLogUseCaseBus)

	// usecase/interactor
	do.Provide(i, interactor.NewLogListInteractor)

	// adapter/presenter
	do.Provide(i, presenter.NewLogListPresenter)

	return i
}
