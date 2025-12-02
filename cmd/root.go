package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "daily-summary",
	Short: "Remind me what i did for may favourite meeting of the day",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("I love dailies!")
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(os.Stderr, err)
		os.Exit(1)
	}
}
