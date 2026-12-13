/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"github.com/d1ngd0/assistant/client"
	"github.com/spf13/cobra"
)

// contextCmd represents the context command
var contextCmd = &cobra.Command{
	Use:   "context",
	Short: "A brief description of your command",
	Long: `A longer description that spans multiple lines and likely contains examples
and usage of using your command. For example:

Cobra is a CLI library for Go that empowers applications.
This application is a tool to generate the needed files
to quickly create a Cobra application.`,
	Run: func(cmd *cobra.Command, args []string) {
		c, err := client.New()
		if err != nil {
			cobra.CheckErr(err)
		}

		c.Context()
	},
}

func init() {
	rootCmd.AddCommand(contextCmd)

	contextCmd.Flags().StringP("session", "s", "default", "The session you want to grab the context for")
}
