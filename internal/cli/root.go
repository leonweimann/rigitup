package cli

import (
	"io"

	"github.com/spf13/cobra"
)

type App struct {
	Dir     string
	Out     io.Writer
	Err     io.Writer
	In      io.Reader
	API     any // TODO: Task 4 -> github.API
	Version string
}

func New(app *App) *cobra.Command {
	root := &cobra.Command{
		Use:           "rigitup",
		Short:         "Configures a GitHub-Repository with rigitup CI/CD",
		Version:       app.Version,
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	return root
}
