package toolpolicy

import (
	"strings"
	"testing"

	"mvdan.cc/sh/v3/syntax"
)

/* TestManagedShellWatch distinguishes a joined shell command from arguments passed directly with --exec. */
func TestManagedShellWatch(t *testing.T) {
	for _, command := range []string{
		"watch grep -x timeout data",
		"watch -tn 1 'grep timeout data'",
		"watch -n \"$interval\" --differences=permanent 'grep timeout data'",
		"watch -q 3 --shotsdir timeout -x grep 'a & b' data",
		"watch --interval=1 -- 'grep \"a & b\" data'",
		"watch -x grep 'a & b' data",
		"watch -txn1 -- printf '%s' 'printf ok &'",
		"env /usr/bin/watch --exec grep \"$pattern\" data",
	} {
		if !ManagedShellAllowed(command) {
			t.Errorf("rejected foreground command %q", command)
		}
	}
	for _, command := range []string{
		"watch 'printf ok &'",
		"watch -tn1 printf ok '&'",
		"watch -d -s ./x --equexit=3 'printf ok &'",
		"watch -sx printf ok '&'",
		"watch --unknown printf ok",
		"watch -n",
		"watch grep -x 'a & b' data",
		"env /usr/bin/watch --interval 1 -- 'timeout 5 ./launch'",
		"watch -x sh -c 'printf ok &'",
		"watch --exec env timeout 5 ./launch",
		"watch printf \"$script\"",
		"watch \"$options\" printf ok",
		"watch -n $interval printf ok",
	} {
		if ManagedShellAllowed(command) {
			t.Errorf("accepted asynchronous or unclassified command %q", command)
		}
	}
}

/* TestWatchOperands keeps option values and command arguments separate. */
func TestWatchOperands(t *testing.T) {
	for _, tt := range []struct {
		options    string
		direct, ok bool
	}{
		{"-tn1", false, true},
		{"-s x --equexit=3 -d", false, true},
		{"-sx --differences=permanent", false, true},
		{"-q 3 --interval=1 --exec", true, true},
		{"-txn1 --", true, true},
		{"--exec=unexpected", false, false},
		{"-z", false, false},
	} {
		file, err := syntax.NewParser().Parse(strings.NewReader("watch "+tt.options+" grep -x data"), "")
		if err != nil {
			t.Fatal(err)
		}
		args := file.Stmts[0].Cmd.(*syntax.CallExpr).Args[1:]
		argv, direct, ok := watchOperands(args)
		if ok != tt.ok || direct != tt.direct || ok && (len(argv) != 3 || runtimeStaticText(argv[0]) != "grep") {
			t.Errorf("options %q: received %d words, direct=%t, ok=%t", tt.options, len(argv), direct, ok)
		}
	}
}
