package cmd

import (
	"do/globals"
	"do/utils"
	"fmt"
	"github.com/spf13/cobra"
)

var setkeyCmd = &cobra.Command{
	Use:   "setkey",
	Short: "Reset your API Key",
	Long:  `Reset your API Key`,
	Run: func(cmd *cobra.Command, args []string) {
		key, _ := cmd.Flags().GetString("key")
		globals.Conf.Token = key

		err := utils.RefreshConfig()

		if err != nil {
			panic(err)
		}

		fmt.Println("Successfully reset your API key")
	},
}

func init() {
	rootCmd.AddCommand(setkeyCmd)

	setkeyCmd.Flags().String("key", "", "API Key")
}
