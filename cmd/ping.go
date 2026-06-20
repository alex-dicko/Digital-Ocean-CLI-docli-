package cmd

import (
	"context"
	"do/globals"
	"fmt"
	"github.com/digitalocean/godo"
	"github.com/go-ping/ping"
	"github.com/spf13/cobra"
)

var pingCmd = &cobra.Command{
	Use:   "ping",
	Short: "Ping all servers",
	Long:  `Perform health checks on all servers.`,
	Run: func(cmd *cobra.Command, args []string) {
		advancedStats, err := cmd.Flags().GetBool("stats")
		count, err := cmd.Flags().GetInt("count")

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

		for _, d := range droplets {
			pinger, err := ping.NewPinger(d.Networks.V4[0].IPAddress)

			if err != nil {
				panic(err)
			}
			pinger.Count = count
			err = pinger.Run()
			if err != nil {
				panic(err)
			}
			stats := pinger.Statistics()

			var serverUp bool = stats.PacketsRecv > 0
			green := "\033[32m"
			orange := "\033[33m"
			red := "\033[31m"
			reset := "\033[0m"

			tick := "\u2714"
			cross := "\u2718"
			warning := "\u26A0"

			ip := d.Networks.V4[0].IPAddress

			if !serverUp {
				fmt.Println(red+cross+reset, ip)
			} else if stats.PacketLoss > 0 {
				fmt.Println(orange+warning+reset, ip)
			} else {
				fmt.Println(green+tick+reset, ip)
			}

			if advancedStats {
				// Print detailed stats nicely
				fmt.Printf("  Packets Sent: %d\n", stats.PacketsSent)
				fmt.Printf("  Packets Received: %d\n", stats.PacketsRecv)
				fmt.Printf("  Packet Loss: %.2f%%\n", stats.PacketLoss)
				fmt.Printf("  Avg RTT: %v\n", stats.AvgRtt)
				fmt.Printf("  Min RTT: %v\n", stats.MinRtt)
				fmt.Printf("  Max RTT: %v\n", stats.MaxRtt)
				fmt.Printf("  StdDev RTT: %v\n", stats.StdDevRtt)
			}

		}
	},
}

func init() {
	rootCmd.AddCommand(pingCmd)

	pingCmd.Flags().Bool("stats", false, "Show advanced stats")
	pingCmd.Flags().Int("count", 3, "Number of packets to send")
}
