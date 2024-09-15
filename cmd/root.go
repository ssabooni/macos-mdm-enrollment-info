package cmd

import (
	"encoding/json"
	"fmt"
	"macos-mdm/mdm"
	"macos-mdm/profiles"
	"os"

	"github.com/spf13/cobra"
)

func newMDMInfoCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "info",
		Short: "Prints MacOS MDM enrollment information",
		Long:  `info command retrieves MDM enrollment information on a MacOS device and outputs it as JSON.`,
		Run: func(cmd *cobra.Command, args []string) {
			info, err := mdm.GetInfo()
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error getting MDM info: %v\n", err)
				os.Exit(1)
			}

			jsonOutput, err := json.MarshalIndent(info, "", "  ")
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error marshalling to JSON: %v\n", err)
				os.Exit(1)
			}

			fmt.Println(string(jsonOutput))
		},
	}
}

func newProfilesCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "profiles",
		Short: "Prints the installed MacOS profiles",
		Long:  `profiles command retrieves the installed MacOS profiles on a MacOS device and outputs them as JSON.`,
		Run: func(cmd *cobra.Command, args []string) {
			profiles, err := profiles.Get()
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error getting MacOS profiles: %v\n", err)
				os.Exit(1)
			}

			jsonOutput, err := json.MarshalIndent(profiles, "", "  ")
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error marshalling to JSON: %v\n", err)
				os.Exit(1)
			}

			fmt.Println(string(jsonOutput))
		},
	}
}

func newRootCmd() *cobra.Command {
	rootCmd := &cobra.Command{
		Use:   "macos-mdm",
		Short: "Prints the information on the device's Apple MDM Enrollment",
	}

	rootCmd.AddCommand(
		newMDMInfoCmd(),
		newProfilesCmd(),
	)

	return rootCmd
}

func Execute() {
	rootCmd := newRootCmd()

	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
