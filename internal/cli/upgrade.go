package cli

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/alialjaffer/s2t/internal/upgrade"
)

var upgradeYes bool

var upgradeCmd = &cobra.Command{
	Use:   "upgrade",
	Short: "Upgrade s2t to the latest GitHub release",
	Long: `upgrade compares the running version with the latest GitHub release and, after
confirmation, downloads the binary for this OS and architecture (see "s2t version"),
verifies its checksum, and replaces the running binary.

Homebrew installs run "brew upgrade" instead, so brew's records stay correct.`,
	Args:          cobra.NoArgs,
	SilenceUsage:  true,
	SilenceErrors: true,
	RunE:          runUpgrade,
}

func init() {
	upgradeCmd.Flags().BoolVarP(&upgradeYes, "yes", "y", false, "upgrade without asking for confirmation")
}

func runUpgrade(cmd *cobra.Command, args []string) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		exe = resolved
	}

	tag, err := upgrade.LatestTag()
	if err != nil {
		return fmt.Errorf("checking latest release: %w", err)
	}
	latest := strings.TrimPrefix(tag, "v")
	if version != "dev" && !upgrade.IsNewer(latest, version) {
		fmt.Printf("s2t %s is up to date.\n", version)
		return nil
	}

	fmt.Printf("New version found! %s -> %s\n", version, latest)
	if !upgradeYes {
		if !isTerminal(os.Stdin) {
			return fmt.Errorf("not a terminal; pass --yes to upgrade without a prompt")
		}
		fmt.Print("Upgrade? [y/N] ")
		answer, _ := bufio.NewReader(os.Stdin).ReadString('\n')
		if a := strings.ToLower(strings.TrimSpace(answer)); a != "y" && a != "yes" {
			return nil
		}
	}

	if upgrade.IsHomebrewPath(exe) {
		c := exec.Command("brew", "upgrade", upgrade.BrewFormula)
		c.Stdout, c.Stderr = os.Stdout, os.Stderr
		return c.Run()
	}
	if err := upgrade.DownloadAndReplace(tag, exe); err != nil {
		return err
	}
	fmt.Printf("Upgraded to %s.\n", latest)
	return nil
}
