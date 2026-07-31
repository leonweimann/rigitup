package root

import (
	"github.com/leonweimann/rigitup/internal/cmd/deps"
	initcmd "github.com/leonweimann/rigitup/internal/cmd/init"
	statuscmd "github.com/leonweimann/rigitup/internal/cmd/status"
	"github.com/spf13/cobra"
)

type Options struct {
	Version string
}

func New(dependencies *deps.Dependencies, opts Options) *cobra.Command {
	cmd := &cobra.Command{
		Use:           "rigitup",
		Short:         "Configures a GitHub-Repository with rigitup CI/CD",
		Version:       opts.Version,
		SilenceUsage:  true,
		SilenceErrors: true,
	}

	cmd.SetIn(dependencies.In)
	cmd.SetOut(dependencies.Out)
	cmd.SetErr(dependencies.ErrOut)
	cmd.AddCommand(initcmd.New(dependencies))
	cmd.AddCommand(statuscmd.New(dependencies))

	return cmd
}
