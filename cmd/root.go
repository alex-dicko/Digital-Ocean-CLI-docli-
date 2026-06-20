package cmd

import (
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:     "docli",
	Version: "1.0.0",
	Short:   "Digital Ocean CLI Tool",
	Long: `This tool is a simple way to manage your servers, create new servers, delete servers etc etc.
	`,
}

func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
}
