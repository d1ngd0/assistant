/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var (
	cfgFile string
	Cfg     *viper.Viper
)

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "ant",
	Short: "Helper application for working with your assistant",
	Long:  `This will become clearer as time goes on`,
	// Run: func(cmd *cobra.Command, args []string) { },
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	Cfg = must(initConfig())
	cobra.CheckErr(rootCmd.Execute())
}

func init() {
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is $HOME/.config/ant.yaml)")

	// Cobra also supports local flags, which will only run
	// when this action is called directly.
	rootCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}

// initConfig is called to initialize the configuration of viper
func initConfig() (*viper.Viper, error) {
	cfg := viper.New()
	if cfgFile != "" {
		// Use config file from the flag.
		cfg.SetConfigFile(cfgFile)
	} else {
		// Find home directory.
		home, err := os.UserHomeDir()
		if err != nil {
			return nil, err
		}

		// Search config in home directory with name ".cobra" (without extension).
		cfg.AddConfigPath(".")
		cfg.AddConfigPath(fmt.Sprintf("%s/.config/hum/", home))
		cfg.SetConfigType("yaml")
		cfg.SetConfigName("config")
	}

	cfg.AutomaticEnv()

	if err := cfg.ReadInConfig(); err != nil {
		return nil, err
	}

	return cfg, nil
}

// must returns the value or exits
func must[T any](v T, err error) T {
	cobra.CheckErr(err)
	return v
}
