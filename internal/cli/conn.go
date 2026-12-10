package cli

import (
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/alialjaffer/s2t/internal/kube"
)

func addConnFlags(cmd *cobra.Command, flags *pflag.FlagSet, c *kube.Conn) {
	flags.StringVarP(&c.Kubeconfig, "kubeconfig", "", "", "path to the kubeconfig file to use; if omitted, kubectl resolves it itself from $KUBECONFIG (colon-separated paths are merged) or falls back to ~/.kube/config")
	flags.StringVarP(&c.Context, "context", "", "", "name of the kubeconfig context to use; if omitted, kubectl uses the current-context")
	cmd.RegisterFlagCompletionFunc("context", contextCompleter(c))
}

func contextCompleter(c *kube.Conn) func(*cobra.Command, []string, string) ([]string, cobra.ShellCompDirective) {
	return func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		return matchPrefix(kube.ContextNames(*c), toComplete), cobra.ShellCompDirectiveNoFileComp
	}
}
