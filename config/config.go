package config

import (
	"do/globals"
	"do/types"
	"do/utils"
	"encoding/json"
	"fmt"
	"log"
	"os"
)

var (
	configPath string
)

func ensureConfigFile(path string) error {
	_, err := os.Stat(path)
	if os.IsNotExist(err) {
		defaultConfig := types.Config{
			Token: "",
			Keys:  []types.SSHKey{},
		}

		configBytes, err := json.MarshalIndent(defaultConfig, "", "  ")
		if err != nil {
			return fmt.Errorf("failed to marshal default config: %w", err)
		}

		err = os.WriteFile(path, configBytes, 0600)
		if err != nil {
			return fmt.Errorf("failed to create config file: %w", err)
		}
		fmt.Println("Created new config file with defaults:", path)
	} else if err != nil {
		return fmt.Errorf("failed to check config file: %w", err)
	}
	return nil
}

func LoadConfig() {
	path, err := utils.GetConfigPath()
	if err != nil {
		log.Fatalf("Failed to get config path: %v", err)
	}
	configPath = path
	//fmt.Println("Using config file:", configPath)

	err = ensureConfigFile(configPath)
	if err != nil {
		log.Fatal(err)
	}

	data, err := os.ReadFile(configPath)
	if err != nil {
		log.Fatal(err)
	}

	err = json.Unmarshal(data, &globals.Conf)
	if err != nil {
		log.Fatal(err)
	}

	if globals.Conf.Token == "" {
		fmt.Print("You have no token set, please enter it now: ")
		fmt.Scanln(&globals.Conf.Token)

		data, err := json.MarshalIndent(globals.Conf, "", "  ")
		if err != nil {
			log.Fatalf("Failed to serialize config: %v", err)
		}

		err = os.WriteFile(configPath, data, 0600)
		if err != nil {
			log.Fatalf("Failed to save config: %v", err)
		}
	}
}
