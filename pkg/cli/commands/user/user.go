package user

import (
	"config_manager/pkg/config"
	"fmt"

	"github.com/spf13/cobra"
)

var UserCmd = &cobra.Command{
	Use:   "user",
	Short: "User management commands",
}

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List users",
	Run: func(cmd *cobra.Command, args []string) {
		cfg := config.Get()
		fmt.Printf("Listing users in space: %s\n", cfg.SpaceID)
		// Your business logic here
	},
}

var createCmd = &cobra.Command{
	Use:   "create <name>",
	Short: "Create a user",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		cfg := config.Get()
		name := args[0]
		fmt.Printf("Creating user '%s' in space: %s\n", name, cfg.SpaceID)
		// Your business logic here
	},
}

func init() {
	UserCmd.AddCommand(listCmd)
	UserCmd.AddCommand(createCmd)
}
