package main

import (
	"do/cmd"
	"do/config"
)

func main() {
	config.LoadConfig()
	cmd.Execute()
}
