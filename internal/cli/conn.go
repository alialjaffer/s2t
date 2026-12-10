package cli

import (
	"github.com/spf13/pflag"

	"github.com/alialjaffer/s2t/internal/kube"
)

func addConnFlags(flags *pflag.FlagSet, c *kube.Conn) {
	flags.StringVarP(&c.Kubeconfig, "kubeconfig", "", "", "path to the kubeconfig file to use; if omitted, kubectl resolves it itself from $KUBECONFIG (colon-separated paths are merged) or falls back to ~/.kube/config")
}
