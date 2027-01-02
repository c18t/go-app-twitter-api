package inject

import (
	"github.com/c18t/go-app-twitter-api/internal/adapter/controller"
	"github.com/c18t/go-app-twitter-api/internal/adapter/presenter"
	"github.com/c18t/go-app-twitter-api/internal/usecase/interactor"
	"github.com/c18t/go-app-twitter-api/internal/usecase/port"
	"github.com/samber/do/v2"
)

var InjectorTweet = AddTweetProvider()

func AddTweetProvider() *do.RootScope {
	var i = Injector.Clone()

	// adapter/controller
	do.Provide(i, controller.NewTweetController)

	// usecase/port
	do.Provide(i, port.NewTweetUseCaseBus)

	// usecase/interactor
	do.Provide(i, interactor.NewTweetPostInteractor)

	// adapter/presenter
	do.Provide(i, presenter.NewTweetPostPresenter)

	return i
}
