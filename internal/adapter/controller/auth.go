package controller

import (
	"github.com/c18t/go-app-twitter-api/internal/core"
	"github.com/c18t/go-app-twitter-api/internal/usecase/port"
	"github.com/samber/do/v2"
	"github.com/spf13/cobra"
)

type AuthController interface {
	core.Controller
}

type authController struct {
	bus port.AuthUseCaseBus `do:""`
}

func NewAuthController(i do.Injector) (AuthController, error) {
	return &authController{
		bus: do.MustInvoke[port.AuthUseCaseBus](i),
	}, nil
}

// Exec reads the client ID here because the config file is not loaded yet when
// the controller is created.
func (c *authController) Exec(cmd *cobra.Command, args []string) (err error) {
	clientID, err := core.ClientID()
	if err != nil {
		return err
	}
	c.bus.Handle(&port.AuthAuthorizeUseCaseInputData{ClientID: clientID})
	return
}
