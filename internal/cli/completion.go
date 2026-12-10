package cli

import (
	"strings"

	"github.com/spf13/cobra"

	"github.com/alialjaffer/s2t/internal/kube"
	"github.com/alialjaffer/s2t/internal/manifest"
)

// completeNamespaces offers real namespace names, fetched live via kubectl,
// for shell completion of --namespace/-n.
var completeNamespaces = namespaceCompleter(&conn)

// namespaceCompleter completes namespaces using the kubeconfig held in *kc,
// so subcommands with their own --kubeconfig variable can reuse it.
func namespaceCompleter(kc *kube.Conn) func(*cobra.Command, []string, string) ([]string, cobra.ShellCompDirective) {
	return func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		return matchPrefix(kube.KubectlResourceNames("namespace", "", *kc), toComplete), cobra.ShellCompDirectiveNoFileComp
	}
}

// completeResourceNames offers real secret or configmap names (per --kind,
// or per a "kind/" prefix already typed into the name itself, e.g. "cm/my-")
// within the namespace already typed on the command line, falling back to
// the kubeconfig's current-context namespace (matching kubectl's own
// resolution) when --namespace isn't typed yet.
var completeResourceNames = nameCompleter(&namespace, &conn)

// nameCompleter completes resource names using the namespace and kubeconfig
// held in *nsFlag and *kc.
func nameCompleter(nsFlag *string, kc *kube.Conn) func(*cobra.Command, []string, string) ([]string, cobra.ShellCompDirective) {
	return func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		return completeNames(*nsFlag, *kc, toComplete)
	}
}

// firstArgNameCompleter is nameCompleter for commands whose later arguments
// are not resource names (set's key=value pairs, edit's single argument).
func firstArgNameCompleter(nsFlag *string, kc *kube.Conn) func(*cobra.Command, []string, string) ([]string, cobra.ShellCompDirective) {
	complete := nameCompleter(nsFlag, kc)
	return func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		if len(args) > 0 {
			return nil, cobra.ShellCompDirectiveNoFileComp
		}
		return complete(cmd, args, toComplete)
	}
}

func completeNames(namespace string, conn kube.Conn, toComplete string) ([]string, cobra.ShellCompDirective) {
	ns := namespace
	if ns == "" {
		if toComplete == "" {
			return nil, cobra.ShellCompDirectiveNoFileComp
		}
		ns = kube.KubectlCurrentNamespace(conn)
	}
	if ns == "" {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}

	k, prefix, rest := kind, "", toComplete
	if alias, name, found := strings.Cut(toComplete, "/"); found {
		if resolved, ok := manifest.KindAliases[alias]; ok {
			k, prefix, rest = resolved, alias+"/", name
		}
	}

	matched := matchPrefix(kube.KubectlResourceNames(k, ns, conn), rest)
	if prefix == "" {
		return matched, cobra.ShellCompDirectiveNoFileComp
	}
	result := make([]string, len(matched))
	for i, m := range matched {
		result[i] = prefix + m
	}
	return result, cobra.ShellCompDirectiveNoFileComp
}

// completeRootArgs completes the root command's positional arguments, which
// accept either a single "[kind/]name" argument or separate "kind name"
// arguments (mirroring kubectl's `get TYPE/NAME` and `get TYPE NAME`). The
// first argument is completed as a resource name via completeResourceNames;
// the second argument (only reachable once the first was a recognized kind)
// is completed as a name of that kind.
func completeRootArgs(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	if len(args) == 1 {
		k, ok := manifest.KindAliases[args[0]]
		if !ok {
			return nil, cobra.ShellCompDirectiveNoFileComp
		}
		ns := namespace
		if ns == "" {
			ns = kube.KubectlCurrentNamespace(conn)
		}
		if ns == "" {
			return nil, cobra.ShellCompDirectiveNoFileComp
		}
		return matchPrefix(kube.KubectlResourceNames(k, ns, conn), toComplete), cobra.ShellCompDirectiveNoFileComp
	}
	return completeResourceNames(cmd, args, toComplete)
}

func matchPrefix(names []string, prefix string) []string {
	if prefix == "" {
		return names
	}
	var matched []string
	for _, n := range names {
		if strings.HasPrefix(n, prefix) {
			matched = append(matched, n)
		}
	}
	return matched
}
