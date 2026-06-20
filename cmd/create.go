package cmd

import (
	"do/globals"
	"fmt"
	"github.com/spf13/cobra"
)

var createCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a server",
	Long:  `Create a server. Very limited server. Can only be upgraded by a higher-up `,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Create command not implemented yet")
		sshs, err := cmd.Flags().GetStringSlice("ssh")
		if err != nil {
			panic(err)
		}

		//fmt.Println(sshs)

		var sshsToUse []string = make([]string, 0)
		for _, name := range sshs {
			for _, ssh := range globals.Conf.Keys {
				if ssh.Name == name {
					sshsToUse = append(sshsToUse, ssh.Key)
					break
				}
			}
		}

		fmt.Println(sshsToUse)
	},
}

func init() {
	rootCmd.AddCommand(createCmd)
	createCmd.Flags().StringSlice("ssh", []string{}, "SSH Keys with access to droplet")
}
