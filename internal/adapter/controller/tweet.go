package controller

import (
	"github.com/c18t/go-app-twitter-api/internal/core"
	"github.com/c18t/go-app-twitter-api/internal/usecase/port"
	"github.com/samber/do/v2"
	"github.com/spf13/cobra"
)

type TweetParams struct {
	JSON bool
}

type TweetController interface {
	core.Controller
	Params() *TweetParams
}

type tweetController struct {
	bus    port.TweetUseCaseBus `do:""`
	params *TweetParams
}

func NewTweetController(i do.Injector) (TweetController, error) {
	return &tweetController{
		bus:    do.MustInvoke[port.TweetUseCaseBus](i),
		params: &TweetParams{},
	}, nil
}

func (c *tweetController) Params() *TweetParams {
	return c.params
}

// Exec reads the client ID here because the config file is not loaded yet when
// the controller is created.
func (c *tweetController) Exec(cmd *cobra.Command, args []string) (err error) {
	clientID, err := core.ClientID()
	if err != nil {
		return err
	}
	c.bus.Handle(&port.TweetPostUseCaseInputData{
		ClientID: clientID,
		Text:     args[0],
		JSON:     c.params.JSON,
	})
	return
}
