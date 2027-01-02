package interactor

import (
	"context"

	"github.com/c18t/go-app-twitter-api/internal/adapter/presenter"
	"github.com/c18t/go-app-twitter-api/internal/usecase/port"
	"github.com/samber/do/v2"
)

type authAuthorizeInteractor struct {
	oauth     port.OAuthGateway                `do:""`
	callback  port.CallbackGateway             `do:""`
	browser   port.Browser                     `do:""`
	tokens    port.TokenRepository             `do:""`
	presenter presenter.AuthAuthorizePresenter `do:""`
}

func NewAuthAuthorizeInteractor(i do.Injector) (port.AuthAuthorizeUseCase, error) {
	return &authAuthorizeInteractor{
		oauth:     do.MustInvoke[port.OAuthGateway](i),
		callback:  do.MustInvoke[port.CallbackGateway](i),
		browser:   do.MustInvoke[port.Browser](i),
		tokens:    do.MustInvoke[port.TokenRepository](i),
		presenter: do.MustInvoke[presenter.AuthAuthorizePresenter](i),
	}, nil
}

func (u *authAuthorizeInteractor) Handle(input *port.AuthAuthorizeUseCaseInputData) {
	if err := u.authorize(context.Background(), input.ClientID); err != nil {
		u.presenter.Suspend(err)
		return
	}
	u.presenter.Complete(&port.AuthAuthorizeUseCaseOutputData{Message: "Authorized. You can now post and read your posts with gatapi."})
}

func (u *authAuthorizeInteractor) authorize(ctx context.Context, clientID string) error {
	authorization := u.oauth.NewAuthorization(clientID)

	// Listen first, so that the browser does not open when the port is in use.
	waiter, err := u.callback.Listen(authorization.State)
	if err != nil {
		return err
	}
	u.presenter.ShowURL(authorization.URL)
	if err := u.browser.Open(authorization.URL); err != nil {
		u.presenter.Warn(err)
	}

	code, err := waiter.Wait(ctx)
	if err != nil {
		return err
	}
	// The code expires in 30 seconds.
	token, err := u.oauth.Exchange(ctx, clientID, code, authorization.Verifier)
	if err != nil {
		return err
	}
	return u.tokens.Save(token)
}
