package cmd


import (
	"github.com/spf13/cobra"
	"fmt"
)

var getCmd = &cobra.Command{
	Use:   "get",
	Short: "Get a value from Redis",
	Long:	`Get a value from Redis by key.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		key, err := cmd.Flags().GetString("key")
		if err != nil {
			return err
		}
		fmt.Println(string(redis.Get(key)))
		return nil
	},
}

func init(){
	rootCmd.AddCommand(getCmd)
}