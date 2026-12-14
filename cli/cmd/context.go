/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"encoding/json/v2"
	"os"

	"github.com/d1ngd0/assistant/client"
	"github.com/spf13/cobra"
)

var (
	contextCmdSession string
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
		cobra.CheckErr(err)

		messages, err := c.Context(contextCmdSession)
		cobra.CheckErr(err)

		err = json.MarshalWrite(os.Stdout, messages)
		cobra.CheckErr(err)
	},
}

func init() {
	rootCmd.AddCommand(contextCmd)
	contextCmd.Flags().StringVarP(&contextCmdSession, "session", "s", "default", "The session you want to grab the context for")
}
