package cmd

import (
	"context"
	"do/globals"
	"fmt"
	"strings"

	"do/utils"

	"github.com/digitalocean/godo"
	"github.com/rivo/tview"
	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List all available servers",
	Long:  `This command will list all available servers. Press enter on a server to SSH into it.`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Fetching servers...")
		name, _ := cmd.Flags().GetString("name")
		db, _ := cmd.Flags().GetBool("db")

		if db {
			listDbs()
		} else {
			listServers(name)
		}
	},
}

func init() {
	rootCmd.AddCommand(listCmd)

	listCmd.Flags().String("name", "", "Filter servers/db by name")
	listCmd.Flags().Bool("db", false, "List databases")
}

func listServers(nameToFilter string) {
	client := godo.NewFromToken(globals.Conf.Token)
	ctx := context.TODO()

	opt := &godo.ListOptions{
		Page:    1,
		PerPage: 200,
	}

	droplets, _, err := client.Droplets.List(ctx, opt)
	if err != nil {
		panic(err)
	}

	app := tview.NewApplication()
	list := tview.NewList()

	for _, droplet := range droplets {
		name := droplet.Name
		ip := droplet.Networks.V4[0].IPAddress
		label := fmt.Sprintf("%s (%s)", name, ip)

		dropletIP := ip

		if nameToFilter == "" || strings.Contains(nameToFilter, name) {
			list.AddItem(label, "", 0, func() {
				app.Stop()
				utils.RunSSH(dropletIP)
			})
		}
	}

	list.SetTitle("Servers").SetBorder(true)
	if err := app.SetRoot(list, true).Run(); err != nil {
		panic(err)
	}
}

func listDbs() {
	client := godo.NewFromToken(globals.Conf.Token)
	ctx := context.TODO()

	opt := &godo.ListOptions{
		Page:    1,
		PerPage: 200,
	}

	clusters, _, err := client.Databases.List(ctx, opt)

	if err != nil {
		panic(err)
	}

	for _, cluster := range clusters {
		print(cluster.Name)
	}
}
