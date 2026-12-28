package toolpolicy

import (
	"strings"

	"mvdan.cc/sh/v3/syntax"
)

/*
watchOperands stops at the first command word. procps watch joins the
remaining words for a shell unless -x or --exec selects direct execution.
The optional value of -d and attached values of -n, -q and -s consume
the rest of a short option cluster.
*/
func watchOperands(args []*syntax.Word) (argv []*syntax.Word, direct, ok bool) {
	for len(args) > 0 {
		flag, known := staticShellWord(args[0], true)
		if !known {
			return nil, false, false
		}
		if !strings.HasPrefix(flag, "-") || flag == "-" {
			break
		}
		args = args[1:]
		if flag == "--" {
			break
		}
		needsValue := false
		if strings.HasPrefix(flag, "--") {
			option, _, attached := strings.Cut(flag, "=")
			switch option {
			case "--interval", "--equexit", "--shotsdir":
				needsValue = !attached
			case "--differences":
			case "--exec", "--beep", "--color", "--no-color", "--errexit", "--chgexit", "--precise",
				"--no-rerun", "--no-title", "--no-wrap", "--help", "--version":
				if attached {
					return nil, false, false
				}
				direct = direct || flag == "--exec"
			default:
				return nil, false, false
			}
		} else {
			if i := strings.IndexAny(flag, "dnqs"); i >= 0 {
				needsValue = flag[i] != 'd' && i == len(flag)-1
				flag = flag[:i]
			}
			if strings.TrimLeft(flag[1:], "bcCegprtwxhv") != "" {
				return nil, false, false
			}
			direct = direct || strings.Contains(flag, "x")
		}
		if needsValue {
			if len(args) == 0 {
				return nil, false, false
			}
			if _, known := staticShellWord(args[0], true); !known && !quotedBuiltinData(args[0]) {
				return nil, false, false
			}
			args = args[1:]
		}
	}
	return args, direct, true
}
