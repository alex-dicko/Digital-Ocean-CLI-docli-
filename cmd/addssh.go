package cmd

import (
	"do/globals"
	"do/types"
	"do/utils"

	"github.com/spf13/cobra"
)

var addsshCmd = &cobra.Command{
	Use:   "addssh",
	Short: "A brief description of your command",
	Long: `A longer description that spans multiple lines and likely contains examples
and usage of using your command. For example:

Cobra is a CLI library for Go that empowers applications.
This application is a tool to generate the needed files
to quickly create a Cobra application.`,
	Run: func(cmd *cobra.Command, args []string) {

		key := types.SSHKey{
			Name: "test1",
			Key:  "test2",
		}
		globals.Conf.Keys = append(globals.Conf.Keys, key)

		err := utils.RefreshConfig()
		if err != nil {
			panic(err)
		}
	},
}

func init() {
	rootCmd.AddCommand(addsshCmd)
}
