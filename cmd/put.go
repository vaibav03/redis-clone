package cmd


import (
	"github.com/spf13/cobra"
	"fmt"
)

var setCmd = &cobra.Command{
	Use:   "set",
	Short: "Set a value in Redis",
	Long:	`Set a value in Redis by key.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		key, err := cmd.Flags().GetString("key")
		value, err := cmd.Flags().GetString("value")
		if err != nil {
			return err
		}
		fmt.Println(redis.Set(key, value))
		return nil
	},
}

func init(){
	rootCmd.AddCommand(setCmd)
}
