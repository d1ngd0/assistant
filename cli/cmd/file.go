/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"errors"
	"fmt"
	"os"

	"github.com/d1ngd0/assistant/client"
	v1 "github.com/d1ngd0/assistant/types/v1"
	"github.com/spf13/cobra"
)

var (
	contextFileCmdSession string
	contextFileCmdRole    string
)

// fileCmd represents the file command
var fileCmd = &cobra.Command{
	Use:   "file",
	Short: "A brief description of your command",
	Long: `A longer description that spans multiple lines and likely contains examples
and usage of using your command. For example:

Cobra is a CLI library for Go that empowers applications.
This application is a tool to generate the needed files
to quickly create a Cobra application.`,
	Args: func(cmd *cobra.Command, args []string) error {
		if len(args) != 1 {
			return errors.New("you must supply a file to send")
		}

		return nil
	},
	Run: func(cmd *cobra.Command, args []string) {
		c, err := client.New()
		cobra.CheckErr(err)

		b, err := os.ReadFile(args[0])
		cobra.CheckErr(err)

		cobra.CheckErr(c.AppendMessage(contextFileCmdSession, v1.Message{
			Content: fmt.Sprintf("File Contents for `%s`\n", args[0]) + string(b),
			Role:    contextFileCmdRole,
		}))
	},
}

func init() {
	contextCmd.AddCommand(fileCmd)
	fileCmd.Flags().StringVarP(&contextFileCmdSession, "session", "s", "default", "The session you want to grab the context for")
	fileCmd.Flags().StringVarP(&contextFileCmdRole, "role", "r", "user", "The role the message is coming from")
}
