package item

import (
	"config_manager/pkg/config"
	"fmt"

	"github.com/spf13/cobra"
)

var ItemCmd = &cobra.Command{
	Use:   "item",
	Short: "Item management commands",
}

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List items",
	Run: func(cmd *cobra.Command, args []string) {
		cfg := config.Get()
		fmt.Printf("Listing items using token: %s and space: %s\n",
			maskSensitive(cfg.Token), cfg.SpaceID)
		// Your business logic here
	},
}

var createCmd = &cobra.Command{
	Use:   "create <name>",
	Short: "Create an item",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		cfg := config.Get()
		name := args[0]
		fmt.Printf("Creating item '%s' using space: %s\n", name, cfg.SpaceID)
		// Your business logic here

		// Example: Update config if needed
		// if newSpaceCreated {
		//     config.Update("space_id", newSpaceID)
		// }
	},
}

func maskSensitive(value string) string {
	if len(value) <= 8 {
		return "****"
	}
	return value[:4] + "****" + value[len(value)-4:]
}

func init() {
	ItemCmd.AddCommand(listCmd)
	ItemCmd.AddCommand(createCmd)
}
