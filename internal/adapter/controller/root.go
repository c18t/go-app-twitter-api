package controller

import (
	"github.com/c18t/go-app-twitter-api/internal/core"
	"github.com/c18t/go-app-twitter-api/internal/usecase/port"
	"github.com/samber/do/v2"
	"github.com/spf13/cobra"
)

type RootParams struct {
	ConfigFile  string
	ShowVersion bool
	Version     string
}

type RootController interface {
	core.Controller
	Params() *RootParams
	InitConfig(cmd *cobra.Command, args []string) (err error)
}

type rootController struct {
	bus    port.RootUseCaseBus `do:""`
	params *RootParams
}

func NewRootController(i do.Injector) (RootController, error) {
	return &rootController{
		bus:    do.MustInvoke[port.RootUseCaseBus](i),
		params: &RootParams{},
	}, nil
}

func (c *rootController) Params() *RootParams {
	return c.params
}

// InitConfig loads the config file before any command runs.
func (c *rootController) InitConfig(cmd *cobra.Command, args []string) (err error) {
	return core.InitConfig(c.params.ConfigFile)
}

func (c *rootController) Exec(cmd *cobra.Command, args []string) (err error) {
	if !c.params.ShowVersion {
		return cmd.Help()
	}
	c.bus.Handle(&port.RootVersionUseCaseInputData{Version: c.params.Version})
	return
}
