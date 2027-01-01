package inject

import (
	"github.com/c18t/go-app-twitter-api/internal/adapter/controller"
	"github.com/c18t/go-app-twitter-api/internal/adapter/presenter"
	"github.com/c18t/go-app-twitter-api/internal/usecase/interactor"
	"github.com/c18t/go-app-twitter-api/internal/usecase/port"
	"github.com/samber/do/v2"
)

var InjectorRoot = AddRootProvider()

func AddRootProvider() *do.RootScope {
	var i = Injector.Clone()

	// adapter/controller
	do.Provide(i, controller.NewRootController)

	// usecase/port
	do.Provide(i, port.NewRootUseCaseBus)

	// usecase/interactor
	do.Provide(i, interactor.NewRootVersionInteractor)

	// adapter/presenter
	do.Provide(i, presenter.NewRootVersionPresenter)

	return i
}
