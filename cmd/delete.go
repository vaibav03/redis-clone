package cmd 
import (
	"github.com/spf13/cobra"
)

var delCmd = &cobra.Command{
	Use:   "delete",
	Short: "Delete a value from Redis",
	Long:	`Delete a value from Redis by key.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		key, err := cmd.Flags().GetString("key")
		if err != nil {
			return err
		}
		redis.Del(key)
		return nil
	},
}


func init(){
	rootCmd.AddCommand(delCmd)
}