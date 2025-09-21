package cli

import (
	"fmt"
	"log"
	"os"

	"github.com/spf13/afero"
	"github.com/spf13/cobra"

	configcmd "config_manager/pkg/cli/commands/config"
	"config_manager/pkg/cli/commands/item"
	"config_manager/pkg/cli/commands/user"
	"config_manager/pkg/config"
)

const APP_NAME = "coo"

var RootCmd = &cobra.Command{
	Use:   APP_NAME,
	Short: "My CLI application",
	Long:  "A CLI application with persistent configuration management",
	PersistentPreRun: func(cmd *cobra.Command, args []string) {
		// This runs before every command and subcommand
		validateRequiredConfig(cmd)
	},
}

// initConfig initializes the configuration manager
func initConfig() {
	if config.IsInitialized() {
		return // Already initialized
	}

	err := config.Initialize(config.Options{
		AppName:    APP_NAME,
		Filesystem: afero.NewOsFs(),
	})
	if err != nil {
		log.Fatalf("Failed to initialize config: %v", err)
	}
}

// validateRequiredConfig checks if required config values are set
func validateRequiredConfig(cmd *cobra.Command) {
	cfg := config.Get()

	// Skip validation for config commands
	if isConfigCommand(cmd) {
		return
	}

	// Check if token is required for this command
	if needsToken(cmd) && cfg.Token == "" {
		fmt.Println("Error: Token not configured. Run 'coo config set token <your-token>'")
		os.Exit(1)
	}

	if needsSpaceID(cmd) && cfg.SpaceID == "" {
		fmt.Println("Error: Space ID not configured. Run 'coo config set space-id <your-space-id>'")
		os.Exit(1)
	}
}

func isConfigCommand(cmd *cobra.Command) bool {
	// Check if this is a config command or subcommand
	current := cmd
	for current != nil {
		if current.Name() == "config" {
			return true
		}
		current = current.Parent()
	}
	return false
}

func needsToken(cmd *cobra.Command) bool {
	return cmd.Name() != "help" && cmd.Name() != "version"
}

func needsSpaceID(cmd *cobra.Command) bool {
	return cmd.Name() != "help" && cmd.Name() != "version"
}

func init() {
	// Initialize config before any commands run
	cobra.OnInitialize(initConfig)

	// Add command packages
	RootCmd.AddCommand(configcmd.ConfigCmd)
	RootCmd.AddCommand(user.UserCmd)
	RootCmd.AddCommand(item.ItemCmd)
}
