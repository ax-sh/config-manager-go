package config

import (
	"config_manager/pkg/config"
	"fmt"
	"os"

	"github.com/k0kubun/pp/v3"
	"github.com/spf13/cobra"
)

var ConfigCmd = &cobra.Command{
	Use:   "config",
	Short: "Manage configuration",
	Long:  "Commands for viewing and updating application configuration",
}

var setCmd = &cobra.Command{
	Use:   "set <key> <value>",
	Short: "Set a configuration value",
	Args:  cobra.ExactArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		key := args[0]
		value := args[1]

		configKey := mapUserKeyToConfigKey(key)
		if configKey == "" {
			fmt.Printf("Error: Unknown configuration key '%s'\n", key)
			fmt.Println("Available keys: token, space-id")
			os.Exit(1)
		}

		if err := config.Update(configKey, value); err != nil {
			fmt.Printf("Error updating configuration: %v\n", err)
			os.Exit(1)
		}

		fmt.Printf("Successfully set %s\n", key)
	},
}

var getCmd = &cobra.Command{
	Use:   "get [key]",
	Short: "Get configuration value(s)",
	Args:  cobra.MaximumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		cfg := config.Get()
		cmd.Println("Configuration file:", pp.Sprint(config.GetConfigPath()))

		if len(args) == 0 {
			fmt.Println("Current configuration:")
			fmt.Printf("  token: %s\n", maskSensitive(cfg.Token))
			fmt.Printf("  space-id: %s\n", cfg.SpaceID)
			return
		}

		key := args[0]
		switch key {
		case "token":
			fmt.Printf("token: %s\n", maskSensitive(cfg.Token))
		case "space-id":
			fmt.Printf("space-id: %s\n", cfg.SpaceID)
		default:
			fmt.Printf("Error: Unknown configuration key '%s'\n", key)
			os.Exit(1)
		}
	},
}

var pathCmd = &cobra.Command{
	Use:   "path",
	Short: "Show configuration file path",
	Run: func(cmd *cobra.Command, args []string) {
		cmd.Printf(pp.Sprint("Configuration file:", config.GetConfigPath()))
	},
}

func mapUserKeyToConfigKey(userKey string) string {
	mapping := map[string]string{
		"token":    "token",
		"space-id": "space_id",
	}
	return mapping[userKey]
}

func maskSensitive(value string) string {
	if len(value) <= 8 {
		return "****"
	}
	return value[:4] + "****" + value[len(value)-4:]
}

func init() {
	ConfigCmd.AddCommand(setCmd)
	ConfigCmd.AddCommand(getCmd)
	ConfigCmd.AddCommand(pathCmd)
}
