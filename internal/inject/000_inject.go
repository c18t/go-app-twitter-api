package inject

import (
	"github.com/c18t/go-app-twitter-api/internal/adapter/gateway"
	"github.com/c18t/go-app-twitter-api/internal/adapter/repository"
	"github.com/c18t/go-app-twitter-api/internal/usecase/interactor"
	"github.com/samber/do/v2"
)

var Injector = AddProvider()

func AddProvider() *do.RootScope {
	var i = do.New()

	// adapter/gateway
	do.Provide(i, gateway.NewHTTPClient)
	do.Provide(i, gateway.NewOAuthGateway)
	do.Provide(i, gateway.NewPostGateway)
	do.Provide(i, gateway.NewTimelineGateway)

	// adapter/repository
	do.Provide(i, repository.NewTokenRepository)

	// usecase/interactor
	do.Provide(i, interactor.NewAccessTokenProvider)

	return i
}
