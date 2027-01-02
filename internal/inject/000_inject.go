package inject

import (
	"github.com/c18t/go-app-twitter-api/internal/adapter/gateway"
	"github.com/c18t/go-app-twitter-api/internal/adapter/repository"
	"github.com/samber/do/v2"
)

var Injector = AddProvider()

func AddProvider() *do.RootScope {
	var i = do.New()

	// adapter/gateway
	do.Provide(i, gateway.NewHTTPClient)
	do.Provide(i, gateway.NewOAuthGateway)

	// adapter/repository
	do.Provide(i, repository.NewTokenRepository)

	return i
}
