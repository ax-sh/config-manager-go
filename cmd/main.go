package main

import (
	"config_manager/pkg/cli"
	"context"

	"os"

	"github.com/charmbracelet/fang"
)

func main() {
	if err := fang.Execute(context.Background(), cli.RootCmd); err != nil {
		os.Exit(1)
	}
	//if err := cli.RootCmd.Execute(); err != nil {
	//	fmt.Fprintf(os.Stderr, "Error: %v\n", err)
	//	os.Exit(1)
	//}
}
