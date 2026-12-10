package kube

import "github.com/alialjaffer/s2t/internal/paths"

// Conn selects which cluster kubectl talks to. The zero value lets kubectl
// resolve everything itself.
type Conn struct {
	Kubeconfig string
	Context    string
}

// Args builds the kubectl global flags for the set fields. Omitting
// --kubeconfig (rather than forwarding $KUBECONFIG's raw value into it) lets
// the kubectl subprocess inherit KUBECONFIG and merge a colon-separated list
// itself; --kubeconfig only accepts a single path.
func (c Conn) Args() ([]string, error) {
	var args []string
	if c.Kubeconfig != "" {
		expanded, err := paths.ExpandHome(c.Kubeconfig)
		if err != nil {
			return nil, err
		}
		args = append(args, "--kubeconfig", expanded)
	}
	if c.Context != "" {
		args = append(args, "--context", c.Context)
	}
	return args, nil
}
