package cli

import (
	"fmt"
	"runtime"

	"github.com/spf13/cobra"

	"github.com/alialjaffer/s2t/internal/upgrade"
)

var versionCmd = &cobra.Command{
	Use:           "version",
	Short:         "Print the version and the OS/arch s2t upgrade would download",
	Args:          cobra.NoArgs,
	SilenceUsage:  true,
	SilenceErrors: true,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Printf("s2t version %s\n", version)
		fmt.Printf(" OS/Arch:       %s/%s\n", runtime.GOOS, runtime.GOARCH)
		fmt.Printf(" Release asset: %s\n", upgrade.AssetName(runtime.GOOS, runtime.GOARCH))
		fmt.Printf(" Go version:    %s\n", runtime.Version())
	},
}
