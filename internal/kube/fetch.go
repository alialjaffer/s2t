package kube

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"github.com/alialjaffer/s2t/internal/paths"
)

// completionTimeout bounds how long a shell-completion kubectl call may run.
// Tab completion must never hang waiting on a slow or unreachable cluster.
const completionTimeout = 2 * time.Second

// FetchResourceJSON shells out to kubectl to fetch a live Secret or
// ConfigMap as JSON. kubectl's JSON output has the same data/binaryData
// shape as a raw manifest file, so jsonParser handles both without any
// extra code.
func FetchResourceJSON(kind, namespace, name, kubeconfig string) ([]byte, error) {
	kcArgs, err := kubeconfigArgs(kubeconfig)
	if err != nil {
		return nil, fmt.Errorf("resolving --kubeconfig: %w", err)
	}

	args := append(kcArgs, "get", kind, name, "-n", namespace, "-o", "json")
	cmd := exec.Command("kubectl", args...)
	out, err := cmd.Output()
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) && strings.Contains(string(exitErr.Stderr), "NotFound") {
			return nil, fmt.Errorf("%s %q not found in namespace %q", kind, name, namespace)
		}
		return nil, fmt.Errorf("kubectl get %s failed: %w", kind, err)
	}
	return out, nil
}

// PatchResource applies a merge patch to a live Secret or ConfigMap via
// kubectl. The payload is passed as a single -p argument (never shell
// interpreted), so values containing quotes or spaces are safe. dryRun adds
// kubectl's server-side dry run, which validates the patch (RBAC, schema,
// admission) without persisting it.
func PatchResource(kind, namespace, name, kubeconfig, payload string, dryRun bool) ([]byte, error) {
	kcArgs, err := kubeconfigArgs(kubeconfig)
	if err != nil {
		return nil, fmt.Errorf("resolving --kubeconfig: %w", err)
	}

	args := append(kcArgs, "patch", kind, name, "-n", namespace, "--type", "merge", "-p", payload)
	if dryRun {
		args = append(args, "--dry-run=server")
	}

	cmd := exec.Command("kubectl", args...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return out, fmt.Errorf("kubectl patch %s %q failed: %w", kind, name, err)
	}
	return out, nil
}

// currentNamespace asks kubectl for the current kubeconfig context's default
// namespace, falling back to "default" if the context doesn't set one -
// mirroring kubectl's own resolution when -n/--namespace is omitted.
func currentNamespace(ctx context.Context, kubeconfig string) (string, error) {
	kcArgs, err := kubeconfigArgs(kubeconfig)
	if err != nil {
		return "", err
	}

	args := append(kcArgs, "config", "view", "--minify", "--output", "jsonpath={..namespace}")
	out, err := exec.CommandContext(ctx, "kubectl", args...).Output()
	if err != nil {
		return "", err
	}

	ns := strings.TrimSpace(string(out))
	if ns == "" {
		ns = "default"
	}
	return ns, nil
}

// ResolveNamespace is the runtime entry point for currentNamespace: no
// artificial timeout (an actual fetch should behave like a normal kubectl
// invocation), and failures are surfaced as a real error.
func ResolveNamespace(kubeconfig string) (string, error) {
	ns, err := currentNamespace(context.Background(), kubeconfig)
	if err != nil {
		return "", fmt.Errorf("determining current namespace: %w", err)
	}
	return ns, nil
}

// DefaultNamespace returns ns unchanged when set, otherwise resolves the
// kubeconfig's current-context namespace, mirroring what kubectl does when
// -n/--namespace is omitted.
func DefaultNamespace(ns, kubeconfig string) (string, error) {
	if ns != "" {
		return ns, nil
	}
	ns, err := ResolveNamespace(kubeconfig)
	if err != nil {
		return "", fmt.Errorf("resolving current namespace: %w", err)
	}
	return ns, nil
}

// KubectlCurrentNamespace is the completion entry point for currentNamespace:
// bounded by completionTimeout, and any failure degrades to "" (no
// completions) rather than an error, consistent with KubectlResourceNames.
func KubectlCurrentNamespace(kubeconfig string) string {
	ctx, cancel := context.WithTimeout(context.Background(), completionTimeout)
	defer cancel()

	ns, err := currentNamespace(ctx, kubeconfig)
	if err != nil {
		return ""
	}
	return ns
}

// KubectlResourceNames lists the names of a resource kind (e.g. "namespace",
// "secret") via kubectl, for use in shell completion. Any failure - kubectl
// missing, no cluster reachable, timeout - returns an empty list rather than
// an error, since tab completion should degrade silently, never crash or hang
// the user's shell.
func KubectlResourceNames(kind, namespace, kubeconfig string) []string {
	kcArgs, err := kubeconfigArgs(kubeconfig)
	if err != nil {
		return nil
	}

	args := append(kcArgs, "get", kind, "-o", "name")
	if namespace != "" {
		args = append(args, "-n", namespace)
	}

	ctx, cancel := context.WithTimeout(context.Background(), completionTimeout)
	defer cancel()

	out, err := exec.CommandContext(ctx, "kubectl", args...).Output()
	if err != nil {
		return nil
	}

	var names []string
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		if line == "" {
			continue
		}
		names = append(names, line[strings.LastIndex(line, "/")+1:])
	}
	return names
}

// kubeconfigArgs builds the "--kubeconfig <path>" argument pair for an
// explicit override, or returns nil if there isn't one. Deliberately omitting
// --kubeconfig (rather than forwarding $KUBECONFIG's raw value into it) lets
// the kubectl subprocess inherit KUBECONFIG from the environment and resolve
// it itself - which matters because --kubeconfig only ever accepts a single
// path, while $KUBECONFIG may be a list of colon-separated paths that kubectl
// merges; passing that list through --kubeconfig would just fail.
func kubeconfigArgs(kubeconfig string) ([]string, error) {
	if kubeconfig == "" {
		return nil, nil
	}
	expanded, err := paths.ExpandHome(kubeconfig)
	if err != nil {
		return nil, err
	}
	return []string{"--kubeconfig", expanded}, nil
}
