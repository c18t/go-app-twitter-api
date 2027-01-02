package cmd

import (
	"github.com/c18t/go-app-twitter-api/internal/adapter/controller"
	"github.com/c18t/go-app-twitter-api/internal/inject"
	"github.com/samber/do/v2"
	"github.com/spf13/cobra"
)

func createLogController() controller.LogController {
	c, err := do.Invoke[controller.LogController](inject.InjectorLog)
	cobra.CheckErr(err)
	return c
}
