package status

import (
	"fmt"

	"github.com/leonweimann/rigitup/internal/cmd/deps"
	"github.com/leonweimann/rigitup/internal/config"
	"github.com/leonweimann/rigitup/internal/detect"
	"github.com/spf13/cobra"
)

func New(dependencies *deps.Dependencies) *cobra.Command {
	return &cobra.Command{
		Use:   "status",
		Short: "Shows the status of the current repository",
		Long: "Shows the rigitup status of the current repository, including: \n" +
			"- Detected profile and reasons for detection\n" +
			"- Config file status and contents\n" +
			"- Profile mismatch if any",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			evidence, err := detect.Detect(dependencies.Dir)
			if err != nil {
				return err
			}

			fmt.Println(evidence.Profile, "\n", evidence.Reasons)

			if configExists, err := detect.HasFile(dependencies.Dir, config.Filename); err != nil || !configExists {
				fmt.Println("No config file found. Please run 'rigitup init' to create one.")
				return nil
			}

			conf, err := config.Load(dependencies.Dir)
			if err != nil {
				return err
			}

			if conf.Profile != evidence.Profile {
				return fmt.Errorf("profile mismatch: config has %s, but detected %s", conf.Profile, evidence.Profile)
			}

			fmt.Println(conf)
			return nil
		},
	}
}
