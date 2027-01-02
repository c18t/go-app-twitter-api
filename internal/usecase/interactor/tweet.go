package interactor

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/c18t/go-app-twitter-api/internal/adapter/presenter"
	"github.com/c18t/go-app-twitter-api/internal/usecase/port"
	"github.com/samber/do/v2"
)

// postURLPrefix needs no user name, which would cost a read request.
const postURLPrefix = "https://x.com/i/web/status/"

type tweetPostInteractor struct {
	tokens    port.AccessTokenProvider     `do:""`
	posts     port.PostGateway             `do:""`
	presenter presenter.TweetPostPresenter `do:""`
}

func NewTweetPostInteractor(i do.Injector) (port.TweetPostUseCase, error) {
	return &tweetPostInteractor{
		tokens:    do.MustInvoke[port.AccessTokenProvider](i),
		posts:     do.MustInvoke[port.PostGateway](i),
		presenter: do.MustInvoke[presenter.TweetPostPresenter](i),
	}, nil
}

func (u *tweetPostInteractor) Handle(input *port.TweetPostUseCaseInputData) {
	post, err := u.post(context.Background(), input)
	if err != nil {
		u.presenter.Suspend(err)
		return
	}
	u.presenter.Complete(&port.TweetPostUseCaseOutputData{
		URL:      postURLPrefix + post.ID,
		Response: post.Response,
		JSON:     input.JSON,
	})
}

func (u *tweetPostInteractor) post(ctx context.Context, input *port.TweetPostUseCaseInputData) (*port.Post, error) {
	if strings.TrimSpace(input.Text) == "" {
		return nil, errors.New("the text is empty")
	}
	// Encoding to JSON would silently replace the invalid bytes.
	if !utf8.ValidString(input.Text) {
		return nil, errors.New("the text is not valid UTF-8")
	}
	accessToken, err := u.tokens.AccessToken(ctx, input.ClientID)
	if err != nil {
		return nil, err
	}
	return u.posts.Create(ctx, accessToken, input.Text)
}
