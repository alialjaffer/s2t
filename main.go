package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

var (
	version    = "dev"
	file       string
	format     string
	namespace  string
	name       string
	only       string
	output     string
	kubeconfig string
	kind       string
	mask       bool
)

var rootCmd = &cobra.Command{
	Use:   "s2t [name] | [kind] [name]",
	Short: "s2t - Kubernetes Secret to Text decoder",
	Example: `  s2t -f secret.yaml                              decode a saved manifest file
  cat secret.json | s2t                           decode piped stdin (format auto-detected)
  s2t db-creds -n prod                            fetch and decode a live secret via kubectl
  s2t -f secret.yaml --only username,password     only print specific keys
  s2t -f secret.yaml -o env                       print as KEY=value pairs
  s2t db-creds -n prod -o yaml                    re-encode a live secret as a patch-ready manifest
  s2t -f app.yaml -k configmap                    decode a ConfigMap manifest instead of a Secret
  s2t cm/app-config -n prod                       fetch a ConfigMap live; kind/name in one argument
  s2t cm app-config -n prod                       fetch a ConfigMap live; kind and name as separate arguments
  s2t diff a.yaml b.yaml                          compare two secrets' decoded contents key by key
  s2t set db-creds -n prod password=s3cret        upsert plaintext keys into a live secret
  s2t edit db-creds -n prod                       edit a live secret's values in $EDITOR`,
	Args:          cobra.MaximumNArgs(2),
	SilenceUsage:  true,
	SilenceErrors: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		resolvedName, resolvedKind := name, kind

		switch len(args) {
		case 2:
			k, ok := kindAliases[args[0]]
			if !ok {
				return fmt.Errorf("unknown resource kind %q (want secret, configmap, or cm)", args[0])
			}
			if cmd.Flags().Changed("kind") && kind != k {
				return fmt.Errorf("--kind %s conflicts with resource kind %q given as a positional argument", kind, k)
			}
			resolvedKind = k
			if name != "" && name != args[1] {
				return fmt.Errorf("conflicting name: positional argument %q and --name %q differ", args[1], name)
			}
			resolvedName = args[1]
		case 1:
			if name != "" && name != args[0] {
				return fmt.Errorf("conflicting name: positional argument %q and --name %q differ", args[0], name)
			}
			resolvedName = args[0]
		}

		return run(cmd, file, format, resolvedKind, namespace, resolvedName, only, output, kubeconfig, mask)
	},
	ValidArgsFunction: completeRootArgs,
}

func init() {
	rootCmd.Version = version

	persistent := rootCmd.PersistentFlags()
	persistent.StringVarP(&format, "format", "t", "any", "input format: yaml, json, kv, sops, or sealed-secret (ignored when fetching a resource by name; sealed-secret requires "+sealedSecretKeyEnvVar+", sops requires the sops CLI on PATH)")
	persistent.StringVarP(&kind, "kind", "k", kindSecret, "resource kind: secret or configmap")

	flags := rootCmd.Flags()
	flags.StringVarP(&kubeconfig, "kubeconfig", "", "", "path to the kubeconfig file to use; if omitted, kubectl resolves it itself from $KUBECONFIG (colon-separated paths are merged) or falls back to ~/.kube/config")
	flags.StringVarP(&file, "file", "f", "", "path to a file containing secret data; omit to read from stdin")
	flags.StringVarP(&namespace, "namespace", "n", "", "kubernetes namespace (used when fetching a resource by name; defaults to the kubeconfig's current context if omitted)")
	flags.StringVarP(&name, "name", "", "", "name of the resource to fetch live via kubectl (same as passing it as the first positional argument); either a plain name (uses --kind) or kind/name, e.g. secret/my-secret, configmap/my-cm, or cm/my-cm")
	flags.StringVarP(&only, "only", "", "", "comma-separated list of keys to print out")
	flags.StringVarP(&output, "output", "o", "", "output format: empty (plain), env, json, jsonc, or yaml (json/jsonc/yaml produce a kubectl-patch-ready manifest; jsonc is compact/unindented)")
	flags.BoolVarP(&mask, "mask", "", false, "replace every value with a fixed-length placeholder; cannot be combined with -o json/jsonc/yaml")

	rootCmd.RegisterFlagCompletionFunc("namespace", completeNamespaces)
	rootCmd.RegisterFlagCompletionFunc("name", completeResourceNames)
	rootCmd.RegisterFlagCompletionFunc("kind", func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		return matchPrefix([]string{kindSecret, kindConfigMap}, toComplete), cobra.ShellCompDirectiveNoFileComp
	})

	rootCmd.AddCommand(diffCmd)
	rootCmd.AddCommand(setCmd)
	rootCmd.AddCommand(editCmd)
	rootCmd.AddCommand(upgradeCmd)
	rootCmd.AddCommand(versionCmd)
}

// completeNamespaces offers real namespace names, fetched live via kubectl,
// for shell completion of --namespace/-n.
var completeNamespaces = namespaceCompleter(&kubeconfig)

// namespaceCompleter completes namespaces using the kubeconfig held in *kc,
// so subcommands with their own --kubeconfig variable can reuse it.
func namespaceCompleter(kc *string) func(*cobra.Command, []string, string) ([]string, cobra.ShellCompDirective) {
	return func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		return matchPrefix(kubectlResourceNames("namespace", "", *kc), toComplete), cobra.ShellCompDirectiveNoFileComp
	}
}

// completeResourceNames offers real secret or configmap names (per --kind,
// or per a "kind/" prefix already typed into the name itself, e.g. "cm/my-")
// within the namespace already typed on the command line, falling back to
// the kubeconfig's current-context namespace (matching kubectl's own
// resolution) when --namespace isn't typed yet.
var completeResourceNames = nameCompleter(&namespace, &kubeconfig)

// nameCompleter completes resource names using the namespace and kubeconfig
// held in *nsFlag and *kc.
func nameCompleter(nsFlag, kc *string) func(*cobra.Command, []string, string) ([]string, cobra.ShellCompDirective) {
	return func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		return completeNames(*nsFlag, *kc, toComplete)
	}
}

// firstArgNameCompleter is nameCompleter for commands whose later arguments
// are not resource names (set's key=value pairs, edit's single argument).
func firstArgNameCompleter(nsFlag, kc *string) func(*cobra.Command, []string, string) ([]string, cobra.ShellCompDirective) {
	complete := nameCompleter(nsFlag, kc)
	return func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		if len(args) > 0 {
			return nil, cobra.ShellCompDirectiveNoFileComp
		}
		return complete(cmd, args, toComplete)
	}
}

func completeNames(namespace, kubeconfig, toComplete string) ([]string, cobra.ShellCompDirective) {
	ns := namespace
	if ns == "" {
		if toComplete == "" {
			return nil, cobra.ShellCompDirectiveNoFileComp
		}
		ns = kubectlCurrentNamespace(kubeconfig)
	}
	if ns == "" {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}

	k, prefix, rest := kind, "", toComplete
	if alias, name, found := strings.Cut(toComplete, "/"); found {
		if resolved, ok := kindAliases[alias]; ok {
			k, prefix, rest = resolved, alias+"/", name
		}
	}

	matched := matchPrefix(kubectlResourceNames(k, ns, kubeconfig), rest)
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
		k, ok := kindAliases[args[0]]
		if !ok {
			return nil, cobra.ShellCompDirectiveNoFileComp
		}
		ns := namespace
		if ns == "" {
			ns = kubectlCurrentNamespace(kubeconfig)
		}
		if ns == "" {
			return nil, cobra.ShellCompDirectiveNoFileComp
		}
		return matchPrefix(kubectlResourceNames(k, ns, kubeconfig), toComplete), cobra.ShellCompDirectiveNoFileComp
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

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(cmd *cobra.Command, file, format, kind, namespace, name, only, output, kubeconfig string, mask bool) error {
	if mask && (output == "json" || output == "jsonc" || output == "yaml") {
		return fmt.Errorf("--mask cannot be combined with -o json/jsonc/yaml: these produce a kubectl-patch-ready payload, and a masked value would silently overwrite the real secret with the literal string %q if applied", maskPlaceholder)
	}

	var (
		raw []byte
		err error
	)

	switch {
	case name != "":
		kind, name, err = resolveKind(kind, name, cmd.Flags().Changed("kind"))
		if err != nil {
			return err
		}
		namespace, err = defaultNamespace(namespace, kubeconfig)
		if err != nil {
			return err
		}
		raw, err = fetchResourceJSON(kind, namespace, name, kubeconfig)
		format = "json" // kubectl -o json always produces JSON, so we force the parser choice
	case file != "":
		raw, err = os.ReadFile(file)
	default:
		if isTerminal(os.Stdin) {
			cmd.Usage()
			os.Exit(1)
		}
		raw, err = io.ReadAll(os.Stdin)
	}

	if err != nil {
		return fmt.Errorf("reading input: %w", err)
	}

	parser, err := parserFor(format, kind)
	if err != nil {
		return err
	}

	data, err := parser.Parse(raw)
	if err != nil {
		return fmt.Errorf("parsing input: %w", err)
	}

	if only != "" {
		filteredKeys := strings.Split(only, ",")
		filteredData := SecretData{}
		for _, key := range filteredKeys {
			sanitizedKey, err := sanitizeKey(key)
			if err != nil {
				continue
			}
			if val, ok := data[sanitizedKey]; ok {
				filteredData[sanitizedKey] = val
			} else {
				return fmt.Errorf("key %q not found", sanitizedKey)
			}
		}
		data = filteredData
	}

	formatter, err := formatterFor(output, kind)
	if err != nil {
		return err
	}

	decoded := decode(os.Stderr, data)
	if mask {
		decoded = maskValues(decoded)
	}
	if err := formatter.Format(os.Stdout, decoded); err != nil {
		return fmt.Errorf("formatting output: %w", err)
	}
	return nil
}

// isTerminal reports whether f is an interactive terminal rather than a pipe
// or redirected file. Used to avoid blocking forever on os.Stdin when the
// user runs the command with no input and no flags.
func isTerminal(f *os.File) bool {
	stat, err := f.Stat()
	if err != nil {
		return false
	}
	return stat.Mode()&os.ModeCharDevice != 0
}

func sanitizeKey(key string) (string, error) {
	sanitizedKey := strings.TrimSpace(key)
	if sanitizedKey == "" {
		return "", errors.New("empty key")
	}
	return sanitizedKey, nil
}
