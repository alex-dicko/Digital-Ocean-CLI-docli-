package utils

import (
	"do/globals"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

func RunSSH(ip string) {
	cmd := exec.Command("ssh", "root@"+ip)

	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin

	fmt.Printf("Connecting to root@%s...\n", ip)
	if err := cmd.Run(); err != nil {
		fmt.Println("Error running SSH:", err)
	}
}

func GetConfigPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	appDir := filepath.Join(dir, "docli")
	err = os.MkdirAll(appDir, 0700)
	if err != nil {
		return "", err
	}
	return filepath.Join(appDir, "config.json"), nil
}

func RefreshConfig() error {
	configBytes, err := json.MarshalIndent(globals.Conf, "", "  ")
	if err != nil {
		return err
	}

	configPath, err := GetConfigPath()
	if err != nil {
		return err
	}

	err = os.WriteFile(configPath, configBytes, 0600)
	if err != nil {
		return err
	}

	return nil
}
