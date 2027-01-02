package interactor

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/c18t/go-app-twitter-api/internal/adapter/presenter"
	"github.com/c18t/go-app-twitter-api/internal/usecase/port"
	"github.com/samber/do/v2"
)

type logListInteractor struct {
	access    port.AccessTokenProvider   `do:""`
	tokens    port.TokenRepository       `do:""`
	timeline  port.TimelineGateway       `do:""`
	presenter presenter.LogListPresenter `do:""`
}

func NewLogListInteractor(i do.Injector) (port.LogListUseCase, error) {
	return &logListInteractor{
		access:    do.MustInvoke[port.AccessTokenProvider](i),
		tokens:    do.MustInvoke[port.TokenRepository](i),
		timeline:  do.MustInvoke[port.TimelineGateway](i),
		presenter: do.MustInvoke[presenter.LogListPresenter](i),
	}, nil
}

func (u *logListInteractor) Handle(input *port.LogListUseCaseInputData) {
	output, err := u.list(context.Background(), input)
	if err != nil {
		u.presenter.Suspend(err)
		return
	}
	u.presenter.Complete(output)
}

// list returns all posts or an error, never a part of them.
func (u *logListInteractor) list(ctx context.Context, input *port.LogListUseCaseInputData) (*port.LogListUseCaseOutputData, error) {
	accessToken, err := u.access.AccessToken(ctx, input.ClientID)
	if err != nil {
		return nil, err
	}
	userID, err := u.userID(ctx, accessToken)
	if err != nil {
		return nil, err
	}

	output := &port.LogListUseCaseOutputData{Range: input.Range, JSON: input.JSON}
	query := port.TimelineQuery{UserID: userID, Start: input.Range.Start, End: input.Range.End}
	requested := map[string]bool{}
	for {
		page, err := u.timeline.Page(ctx, accessToken, query)
		if err != nil {
			return nil, err
		}
		output.Posts = append(output.Posts, page.Posts...)
		output.Warnings = append(output.Warnings, page.Warnings...)
		output.Responses = append(output.Responses, page.Response)
		if page.NextToken == "" {
			break
		}
		// Each request can be billed, so do not follow a loop.
		if requested[page.NextToken] {
			return nil, errors.New("get posts: X returned the same next page twice")
		}
		requested[page.NextToken] = true
		query.PageToken = page.NextToken
	}
	// X returns the newest first.
	slices.Reverse(output.Posts)
	return output, nil
}

// userID returns the saved ID, or asks X once and saves it with the token.
func (u *logListInteractor) userID(ctx context.Context, accessToken string) (string, error) {
	token, err := u.tokens.Load()
	if err != nil {
		return "", err
	}
	if token.UserID != "" {
		return token.UserID, nil
	}
	if token.UserID, err = u.timeline.UserID(ctx, accessToken); err != nil {
		return "", err
	}
	if err := u.tokens.Save(token); err != nil {
		return "", fmt.Errorf("save the user ID: %w", err)
	}
	return token.UserID, nil
}
