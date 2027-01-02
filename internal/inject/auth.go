package inject

import (
	"github.com/c18t/go-app-twitter-api/internal/adapter/controller"
	"github.com/c18t/go-app-twitter-api/internal/adapter/gateway"
	"github.com/c18t/go-app-twitter-api/internal/adapter/presenter"
	"github.com/c18t/go-app-twitter-api/internal/usecase/interactor"
	"github.com/c18t/go-app-twitter-api/internal/usecase/port"
	"github.com/samber/do/v2"
)

var InjectorAuth = AddAuthProvider()

func AddAuthProvider() *do.RootScope {
	var i = Injector.Clone()

	// adapter/controller
	do.Provide(i, controller.NewAuthController)

	// usecase/port
	do.Provide(i, port.NewAuthUseCaseBus)

	// usecase/interactor
	do.Provide(i, interactor.NewAuthAuthorizeInteractor)

	// adapter/presenter
	do.Provide(i, presenter.NewAuthAuthorizePresenter)

	// adapter/gateway
	do.Provide(i, gateway.NewCallbackGateway)
	do.Provide(i, gateway.NewBrowser)

	return i
}
