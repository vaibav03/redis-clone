package cmd 

import (
	"github.com/spf13/cobra"
)

var redis = &Redis{}

var rootCmd = &cobra.Command{
	Use:   "redis",
	Short: "Redis CLI",
	Long:	`A simple Redis CLI application built with Go and Cobra.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		port, err := cmd.Flags().GetString("port")
		if err != nil {
			return err
		}

		redis = &Redis{
			Port: port,
		}
		return nil
	},
}
