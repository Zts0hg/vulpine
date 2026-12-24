package packageconfig

import (
	"fmt"
	"regexp"
	"strings"
)

/* Service declares one explicitly launched adapter, independent of scenario workers. */
type Service struct {
	/* Version identifies the service protocol independently of the host API. */
	Version int `json:"version"`
	/* Command names a package-relative executable followed by literal arguments. */
	Command []string `json:"command"`
	/* Env lists credential variable names reserved for the adapter process. */
	Env []string `json:"env,omitempty"`
}

var credentialName = regexp.MustCompile("^[A-Za-z_][A-Za-z0-9_]*$")

/* validate checks declarations without resolving credentials or starting a child. */
func (s Service) validate() error {
	if s.Version != 1 {
		return fmt.Errorf("service.version must be 1")
	}
	if len(s.Command) == 0 {
		return fmt.Errorf("service.command requires a package-relative executable")
	}
	for i, arg := range s.Command {
		if arg == "" || strings.ContainsRune(arg, 0) {
			return fmt.Errorf("service.command[%d] must be a nonempty string without NUL", i)
		}
	}
	name, err := cleanResourcePath(s.Command[0])
	if err != nil || name == "." || strings.TrimSpace(name) == "" {
		return fmt.Errorf("service.command requires a package-relative executable")
	}
	seen := make(map[string]bool)
	for i, key := range s.Env {
		upper := strings.ToUpper(key)
		switch upper {
		case "HOME", "PATH", "TMPDIR", "TEMP", "TMP", "SYSTEMROOT", "USERPROFILE":
			return fmt.Errorf("service.env[%d] cannot reserve an operating system variable", i)
		}
		if !credentialName.MatchString(key) || seen[upper] {
			return fmt.Errorf("service.env[%d] must be a unique environment variable name", i)
		}
		seen[upper] = true
	}
	return nil
}
