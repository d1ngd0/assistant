/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"

	"github.com/d1ngd0/assistant/client"
	v1 "github.com/d1ngd0/assistant/types/v1"
	"github.com/spf13/cobra"
)

var (
	contextCmdCmdSession string
	contextCmdCmdRole    string
)

// cmdCmd represents the cmd command
var cmdCmd = &cobra.Command{
	Use:   "cmd",
	Short: "A brief description of your command",
	Long: `A longer description that spans multiple lines and likely contains examples
and usage of using your command. For example:

Cobra is a CLI library for Go that empowers applications.
This application is a tool to generate the needed files
to quickly create a Cobra application.`,
	Run: func(cmd *cobra.Command, args []string) {
		c, err := client.New()
		cobra.CheckErr(err)

		var b bytes.Buffer
		command := exec.Command(args[0], args[1:]...)
		command.Stdin = os.Stdin
		command.Stdout = &b

		cobra.CheckErr(command.Run())

		cobra.CheckErr(c.AppendMessage(contextCmdCmdSession, v1.Message{
			Content: fmt.Sprintf("`%s`\n", command) + b.String(),
			Role:    contextCmdCmdRole,
		}))
	},
}

func init() {
	contextCmd.AddCommand(cmdCmd)
	cmdCmd.Flags().StringVarP(&contextCmdCmdSession, "session", "s", "default", "The session you want to grab the context for")
	cmdCmd.Flags().StringVarP(&contextCmdCmdRole, "role", "r", "user", "The role the message is coming from")
}
