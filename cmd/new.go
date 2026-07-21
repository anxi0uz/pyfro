package cmd

import (
	"github.com/anxi0uz/pyfro/internal/gen"
	"github.com/spf13/cobra"
)

var newCmd = &cobra.Command{
	Use:   "new <project-name>",
	Short: "Create a FastAPI project",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return gen.Generate(args[0])
	},
}
