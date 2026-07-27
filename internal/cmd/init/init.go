package init

import (
	"github.com/leonweimann/rigitup/internal/cmd/deps"
	"github.com/spf13/cobra"
)

func New(dependencies *deps.Dependencies) *cobra.Command {
	return &cobra.Command{
		Use:   "init",
		Short: "Initializes a GitHub-Repository with rigitup CI/CD",
		RunE: func(cmd *cobra.Command, args []string) error {
			return nil
		},
	}
}
