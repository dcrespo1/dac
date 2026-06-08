package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/dcrespo1/dac/internal/generate"
	scsInit "github.com/dcrespo1/dac/internal/init"
)

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

var rootCmd = &cobra.Command{
	Use:   "scs",
	Short: "SharedCustomerTeam tooling for inventory and runbook management",
}

var (
	templateOverride string
	outputPath       string
)

var generateCmd = &cobra.Command{
	Use:   "generate <file|dir>",
	Short: "Generate a runbook from an inventory YAML file or directory",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		target := args[0]

		opts := generate.Options{
			TemplatePath: templateOverride,
		}

		info, err := os.Stat(target)
		if err != nil {
			return fmt.Errorf("cannot access %q: %w", target, err)
		}

		if info.IsDir() {
			if outputPath != "" {
				return fmt.Errorf("--output cannot be used with a directory target")
			}
			return generate.Dir(target, opts)
		}

		return generate.File(target, outputPath, opts)
	},
}

var force bool

var initCmd = &cobra.Command{
    Use:   "init",
    Short: "Initialize a new project with the inventory schema",
    Args:  cobra.NoArgs,
    RunE: func(cmd *cobra.Command, args []string) error {
        return scsInit.Run(scsInit.Options{
            Force: force,
        })
    },
}


func init() {
	generateCmd.Flags().StringVarP(&templateOverride, "template", "t", "", "path to a custom template file (overrides embedded default)")
	generateCmd.Flags().StringVarP(&outputPath, "output", "o", "", "output file path (single file mode only)")
	initCmd.Flags().BoolVarP(&force, "force", "f", false, "overwrite existing schema without prompting")

    rootCmd.AddCommand(initCmd)
	rootCmd.AddCommand(generateCmd)
}