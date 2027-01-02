package port

import (
	"fmt"

	"github.com/c18t/go-app-twitter-api/internal/core"
	"github.com/samber/do/v2"
)

type TweetUseCaseInputData interface{}
type TweetUseCaseOutputData interface{}

type TweetPostUseCaseInputData struct {
	TweetUseCaseInputData
	ClientID string
	Text     string
	JSON     bool
}
type TweetPostUseCaseOutputData struct {
	TweetUseCaseOutputData
	URL string
	// Response is the response body from X. JSON asks to print it instead of
	// URL.
	Response []byte
	JSON     bool
}
type TweetPostUseCase interface {
	core.UseCase
	Handle(input *TweetPostUseCaseInputData)
}

type TweetUseCaseBus interface {
	Handle(input TweetUseCaseInputData)
}
type tweetUseCaseBus struct {
	post TweetPostUseCase `do:""`
}

func NewTweetUseCaseBus(i do.Injector) (TweetUseCaseBus, error) {
	return &tweetUseCaseBus{
		post: do.MustInvoke[TweetPostUseCase](i),
	}, nil
}

func (bus *tweetUseCaseBus) Handle(input TweetUseCaseInputData) {
	switch data := input.(type) {
	case *TweetPostUseCaseInputData:
		bus.post.Handle(data)
	default:
		panic(fmt.Errorf("handler for '%T' is not implemented", data))
	}
}
