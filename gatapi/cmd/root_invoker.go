package cmd

import (
	"github.com/c18t/go-app-twitter-api/internal/adapter/controller"
	"github.com/c18t/go-app-twitter-api/internal/inject"
	"github.com/samber/do/v2"
	"github.com/spf13/cobra"
)

// createRootController returns the controller shared by the root command's
// flags and hooks. The container resolves it once, so every call returns the
// same instance.
func createRootController() controller.RootController {
	c, err := do.Invoke[controller.RootController](inject.InjectorRoot)
	cobra.CheckErr(err)
	return c
}
