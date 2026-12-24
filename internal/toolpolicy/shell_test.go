package toolpolicy

import "testing"

/*
TestManagedShellKeepsDevelopmentCommands isolates service restrictions
from the narrower child policy and the ordinary interactive shell.
*/
func TestManagedShellKeepsDevelopmentCommands(t *testing.T) {
	for _, command := range []string{"git status", "git switch topic", "go test ./...", "npm test", "make build", "python3 -m pytest", "echo hello > result.txt", "./launch", "env CI=true go test ./..."} {
		if !ManagedShellAllowed(command) {
			t.Errorf("rejected %s", command)
		}
	}
	for _, command := range []string{"sleep 1 &", "setsid sleep 1", "nohup ./launch", "env /usr/bin/setsid sleep 1", "'setsid' sleep 1", "tmux new-session -d './launch'", "/usr/bin/daemonize ./launch", "echo hi && disown", "bash -c 'setsid ./launch'"} {
		if ManagedShellAllowed(command) {
			t.Errorf("accepted %s", command)
		}
	}
}

/* TestManagedShellConditionals keeps foreground tests reviewable and checks commands in their operands and branches. */
func TestManagedShellConditionals(t *testing.T) {
	for _, command := range []string{
		"[ -f go.mod ] && go test ./...",
		"[ -f go.mod ]",
		"'[' -f go.mod ]",
		"[[ -f go.mod ]]",
		"sh -c '[ -f go.mod ] && go test ./...'",
		"bash -c '[[ -f go.mod ]]'",
	} {
		if !ManagedShellAllowed(command) {
			t.Errorf("rejected foreground conditional %q", command)
		}
		if readOnly, _, parsed := AssessShell(command, "", ""); !parsed || readOnly {
			t.Errorf("expected ordinary permission review for %q", command)
		}
		if synchronous, parsed := AssessSynchronousShell(command); !parsed || synchronous {
			t.Errorf("expected child restriction for %q", command)
		}
	}
	for _, command := range []string{
		"[a]t now",
		"*/[ -f go.mod ]",
		"$cmd -f go.mod ]",
		"[ -f go.mod ] && timeout 1 ./launch",
		"[[ -f go.mod ]] || setsid ./launch",
		"[[ -f go.mod ]] &",
		`[ -n "$(nohup ./launch)" ]`,
		`[[ -n "$(setsid ./launch)" ]]`,
		"[[ -e <(echo hello) ]]",
		"bash -c '[[ -f go.mod ]] && $cmd'",
	} {
		if ManagedShellAllowed(command) {
			t.Errorf("accepted restricted command %q", command)
		}
	}
}

/* TestManagedShellLaunchers checks explicit changes of process group, including forwarded commands. */
func TestManagedShellLaunchers(t *testing.T) {
	for _, command := range []string{
		"timeout 5 sleep 1", "/usr/bin/gtimeout 5 sleep 1", "env CI=true /opt/bin/timeout 5 ./launch",
		"genv -i gtimeout 5 sleep 1", "nice -n 3 timeout 1 ./launch", "command -- gtimeout 5 ./launch",
		"env -iu CI timeout 1 ./launch", "exec -la worker gtimeout 1 ./launch",
		"find . -exec sh -c 'printf ok' \\; -exec timeout 5 ./launch {} +",
		"exec -a worker /usr/bin/timeout 5 ./launch", "busybox timeout 5 ./launch",
		"find . -exec timeout 5 ./launch {} +", "xargs -n 1 gtimeout 1 ./launch",
		"env -S 'timeout 5 ./launch'", "env CI=true gnohup ./launch", "script -qc ./launch /dev/null",
		"zellij attach --create", "dvtm", "open -a Terminal", "xdg-open ./launch", "ssh-agent -s",
		"set -m; ./launch", "bash -mc './launch'", "bash -o monitor -c './launch'",
	} {
		if ManagedShellAllowed(command) {
			t.Errorf("accepted %q", command)
		}
	}
	for _, command := range []string{
		"git grep timeout", "env CI=true git grep timeout", "command -v timeout", "printf gtimeout",
		"nice -n 3 git grep timeout", "find . -name timeout", "env PATH=\"$PATH\" make build",
		"env CI=true go test ./...", "env -i PATH=/usr/bin make build", "set -eo pipefail; npm test",
	} {
		if !ManagedShellAllowed(command) {
			t.Errorf("rejected %q", command)
		}
	}
}

/* TestManagedShellWrapperOperands distinguishes programs from the data those programs receive. */
func TestManagedShellWrapperOperands(t *testing.T) {
	for _, command := range []string{
		"git ls-files -z | xargs -0 grep -n timeout",
		"xargs -0n 2 -P 3 -- grep -n ./script",
		"gxargs -I timeout printf '%s' timeout",
		"xargs -E timeout -I{} sh -c 'grep timeout \"$1\"' sh {}",
		"xargs --arg-file script --max-args 1 git grep timeout",
		"xargs -n1 nice -n 3 grep timeout",
		"busybox grep timeout",
		"env CI=true stdbuf -oL grep -n timeout",
		"sudo -u user grep -n timeout",
		"flock ./script grep timeout",
		"flock lock -c 'grep timeout data'",
		"prlimit --nofile=128 grep -n timeout",
		"tar -cf out.tar ./script",
		"tar -I 'gzip -9' -cf out.tar ./script",
		"tar -cf out.tar -- -Itimeout",
		"gtar -cf timeout ./script",
		"bsdtar -cf out.tar ./script",
		"cpio -i script",
		"sort -o script ./timeout",
		"gsort -- ./script",
		"sort --compress-program gzip ./script",
		"find . -exec xargs -0 grep timeout {} +",
		"bash -c 'tar -cf out.tar ./script'",
	} {
		if !ManagedShellAllowed(command) {
			t.Errorf("rejected foreground command %q", command)
		}
		if readOnly, _, parsed := AssessShell(command, "", ""); !parsed || readOnly {
			t.Errorf("expected ordinary permission review for %q", command)
		}
	}
	for _, command := range []string{
		"xargs -0n 2 -P 3 -- /usr/bin/timeout 5 ./launch",
		"gxargs -I item env CI=true gtimeout 5 ./launch item",
		"xargs -E timeout -I{} sh -c 'timeout 5 ./launch' sh {}",
		"xargs --arg-file data --max-args 1 sh -c 'setsid ./launch'",
		"xargs -n1 nice -n 3 timeout 5 ./launch",
		"busybox xargs -0 timeout 5 ./launch",
		"env CI=true stdbuf -o L timeout 5 ./launch",
		"sudo -u user gtimeout 5 ./launch",
		"flock lock timeout 5 ./launch",
		"flock lock -c 'timeout 5 ./launch'",
		"su root -c 'timeout 5 ./launch'",
		"prlimit --nofile=128 timeout 5 ./launch",
		"tar -I timeout -cf out.tar .",
		"gtar -cIsetsid -f out.tar .",
		"bsdtar --use-compress-program=/bin/timeout -cf out.tar .",
		"tar --to-command='timeout 5 ./launch' -xf in.tar",
		"tar --to-command='sh -c \"setsid ./launch\"' -xf in.tar",
		"cpio --to-command 'setsid ./launch' -i",
		"sort --compress-program=timeout data",
		"gsort --compress-program /usr/bin/setsid data",
		"find . -exec xargs -0 timeout 5 ./launch {} +",
	} {
		if ManagedShellAllowed(command) {
			t.Errorf("accepted launcher %q", command)
		}
	}
}

/* TestManagedShellForwardedCommand checks the same command position with a launcher and a data operand. */
func TestManagedShellForwardedCommand(t *testing.T) {
	for _, prefix := range []string{
		"xargs -0n2 -P 3", "gxargs -I {} --", "xargs --max-args=1 -a data", "xargs -E end",
		"sudo -u user", "doas -u user", "sudo -n --user=user CI=true", "chroot /tmp",
		"runuser -u user --", "runuser --user=user --", "runuser -u user", "setpriv --reuid 0", "nsenter -t 1", "setarch -R",
		"ionice -c 2", "chrt -r 1", "taskset -c 0", "runcon context", "gruncon -u user",
		"arch -x86_64", "arch -arch arm64", "caffeinate -i", "faketime -f +1d", "flock -w 10 lock",
		"ltrace -f", "sudo -B", "setarch x86_64 -R",
		"perf stat", "stdbuf -o L", "gstdbuf --output=L", "watch -n 1",
		"/usr/bin/time -o script", "systemd-nspawn -D /", "bwrap --bind /tmp /tmp --",
	} {
		if !ManagedShellAllowed(prefix + " grep timeout") {
			t.Errorf("rejected search after %q", prefix)
		}
		if ManagedShellAllowed(prefix + " timeout 5 ./launch") {
			t.Errorf("accepted launcher after %q", prefix)
		}
	}
}

/* TestManagedShellNestedCommand checks shell option operands on either side of -c. */
func TestManagedShellNestedCommand(t *testing.T) {
	for _, prefix := range []string{
		"bash -o pipefail -c", "bash -eo pipefail -c", "bash +o pipefail -c", "bash -O extglob -ec",
		"bash -c -o pipefail", "bash -co pipefail", "bash -c --", "bash --norc --noprofile -c",
		"bash --rcfile ./config -c", "env CI=true /bin/bash -o pipefail -lc",
		"command sh -o errexit -c", "busybox ash -o errexit -c", "ksh93 -o errexit -c",
	} {
		for _, payload := range []string{"'sleep 1 &'", "'setsid ./launch'", "'timeout 5 ./launch'"} {
			if ManagedShellAllowed(prefix + " " + payload) {
				t.Errorf("accepted %s %s", prefix, payload)
			}
		}
		if !ManagedShellAllowed(prefix + " 'go test ./...'") {
			t.Errorf("rejected foreground command following %s", prefix)
		}
	}
}

/* TestManagedShellInterpreterInput distinguishes explicit scripts from input data. */
func TestManagedShellInterpreterInput(t *testing.T) {
	for _, shell := range []string{"bash", "sh -s", "env bash -s -- arg", "command sh", "/bin/tcsh -f", "busybox ash"} {
		for _, input := range []string{
			" <<'END'\nprintf ok &\nEND", " 0<<END\nsetsid ./launch\nEND",
			" <<-\"END\"\n\ttimeout 1 printf ok\n\tEND", " <<< 'printf item &'",
			" <<< \"$script\"", " <<END\n$script\nEND",
		} {
			if ManagedShellAllowed(shell + input) {
				t.Errorf("accepted %q", shell+input)
			}
		}
		for _, input := range []string{
			" <<'END'\nprintf 'hello\\n'\nEND", " <<END\nprintf timeout\nEND",
			" <<< 'grep setsid data'", " <<'END'\nEND",
		} {
			if !ManagedShellAllowed(shell + input) {
				t.Errorf("rejected %q", shell+input)
			}
		}
	}
	for _, command := range []string{
		"cat <<'END'\nprintf ok &\nEND", "grep item <<< 'printf item &'",
		"bash script.sh <<< 'printf item &'", "bash -c 'cat' <<< 'printf item &'",
		"sh 3<<END\nprintf ok &\nEND", "cat <<'END'\n$script\nEND\nprintf ok",
		"bash <<< 'printf ok'\ncat <<< 'printf denied &'",
		"cat <<'END' | sh\nprintf ok\nEND", "printf '%s\\n' 'printf ok' | bash",
		"echo 'printf ok' | sh -s", "printf 'grep timeout' | env sh",
		"printf '%s\\n' 'printf item &' | cat", "bash -s arg <<< 'printf ok'",
	} {
		if !ManagedShellAllowed(command) {
			t.Errorf("rejected data %q", command)
		}
	}
	for _, command := range []string{
		"(sh) <<'END'\nprintf item &\nEND", "{ sh; } <<< 'printf item &'",
		"bash -c 'sh' <<< 'printf item &'", "bash -s arg <<< 'printf item &'",
		"cat <<'END' | sh\nprintf item &\nEND", "printf 'printf item &' | sh",
		"echo 'printf item &' | env bash", "printf '%s\\n' 'printf item &' | sh -s",
		"bash /dev/stdin <<< 'printf item &'", "source /dev/stdin <<< 'printf item &'",
		"sh <<'END'\nprintf ok\nprintf item &\nEND",
	} {
		if ManagedShellAllowed(command) {
			t.Errorf("accepted nested input %q", command)
		}
	}
}

/* TestManagedShellCommandModes covers combined and forwarded interpreter options. */
func TestManagedShellCommandModes(t *testing.T) {
	for _, prefix := range []string{"csh -c", "/bin/tcsh -fc", "env /bin/csh -fc", "command tcsh -c", "fish -c", "fish --command", "bash5.2 -c"} {
		if ManagedShellAllowed(prefix+" 'printf ok &'") || ManagedShellAllowed(prefix+" 'setsid ./launch'") {
			t.Errorf("accepted %q", prefix)
		}
		if !ManagedShellAllowed(prefix + " 'printf ok'") {
			t.Errorf("rejected foreground %q", prefix)
		}
	}
}

/* TestManagedShellCompletionWords checks substitutions on the second expansion of a word list. */
func TestManagedShellCompletionWords(t *testing.T) {
	for _, prefix := range []string{"compgen ", "builtin compgen ", "command -- compgen ", "complete "} {
		for _, args := range []string{
			"-W '$(printf item &)'", "-W'$(setsid ./launch)'", "-o default -W 'ok $(timeout 5 ./launch)'",
			"-W '# $(printf item &)'", "-W '`setsid ./launch`'", "-fW\"\\$(printf item &)\"",
			"-W '$(eval \"printf item &\")'", "-W '$(compgen -W \"\\$(printf item &)\")'",
			"-W \"$words\" -- timeout", "-W '$(printf unfinished'", "-W '<(printf item)'",
		} {
			if ManagedShellAllowed(prefix + args) {
				t.Errorf("accepted %q", prefix+args)
			}
		}
		for _, args := range []string{
			"-W 'timeout setsid'", "-fW'foreground jobs'", "-W ''", "-W '开发 测试'",
			"-W '$(printf timeout)'", "-P \"$prefix\" -W 'ok $(git grep setsid)'",
		} {
			if !ManagedShellAllowed(prefix + args) {
				t.Errorf("rejected %q", prefix+args)
			}
		}
	}
}

/* TestManagedShellQuotedScripts checks the text a wrapper receives after outer quote removal. */
func TestManagedShellQuotedScripts(t *testing.T) {
	for _, script := range []string{
		"tar --to-command=\"$script\" -xf file", "gtar -cI\"$script\" -f file .",
		"su -c\"$script\" user", "runuser --session-command=\"$script\" user",
		"bash -c \"$script\"", "flock lock -c \"$script\"",
	} {
		if ManagedShellAllowed(script) {
			t.Errorf("accepted unclassified script %q", script)
		}
	}
	for _, prefix := range []string{
		"bash -c ", "sh -ec ", "env bash -o pipefail -c ", "bash -c -- ",
		"flock lock -c ", "su root --command ", "runuser -c ", "su root -c", "su --command=",
		"su -lc ", "su root --session-command=", "runuser user -c ", "flock lock -xc ",
		"tar --to-command=", "gtar -cI", "bsdtar --use-compress-program ", "cpio --to-command ",
	} {
		for _, arg := range []string{
			`"\"timeout\" 1 printf ok"`, `"\"eval\" 'printf ok &'"`,
			`"\"/usr/bin/setsid\" ./launch"`, `"\$runner ./launch"`,
		} {
			if ManagedShellAllowed(prefix + arg) {
				t.Errorf("accepted %q", prefix+arg)
			}
		}
		for _, arg := range []string{`"\"printf\" timeout"`, `"grep \"setsid\" data"`, `"printf '%s' \"\$value\""`} {
			if !ManagedShellAllowed(prefix + arg) {
				t.Errorf("rejected %q", prefix+arg)
			}
		}
	}
}

/* TestManagedShellBuiltinCommands checks the command text Bash executes now or as an event handler. */
func TestManagedShellBuiltinCommands(t *testing.T) {
	for _, prefix := range []string{"", "builtin ", "command -- ", "command builtin "} {
		for _, command := range []string{
			"eval 'printf ok &'", "eval -- printf ok '&'", "eval 'printf ok;' setsid ./launch",
			"eval 'printf ok' \"$extra\"", "eval '$program arg'", "eval 'printf ok; ('",
			"trap 'printf ok &' EXIT", "trap -- 'setsid ./launch' INT TERM",
			"trap \"$action\" EXIT", "trap 'eval \"timeout 5 ./launch\"' EXIT",
			"mapfile -tC 'printf ok &' -c 1 lines", "readarray -C'setsid ./launch' lines",
			"mapfile -d '' -t -C \"$callback\" lines", "readarray -c1 -C 'eval \"printf ok &\"'",
		} {
			if ManagedShellAllowed(prefix + command) {
				t.Errorf("accepted %q", prefix+command)
			}
		}
		for _, command := range []string{
			"eval -- printf '%s' timeout", "eval 'git grep setsid'", "eval 'printf \"%s\" \"$value\"'",
			"trap 'printf timeout' EXIT", "trap -- 'git grep setsid' INT TERM", "trap '' PIPE",
			"trap - EXIT", "trap -p EXIT", "trap -l", "trap INT",
			"mapfile -d '' -t lines", "readarray -C 'printf timeout' -c 1 lines",
		} {
			if !ManagedShellAllowed(prefix + command) {
				t.Errorf("rejected %q", prefix+command)
			}
			if synchronous, parsed := AssessSynchronousShell(prefix + command); !parsed || synchronous {
				t.Errorf("expected child restriction for %q", prefix+command)
			}
		}
	}
}

/* TestManagedShellBuiltinOperands distinguishes option values, command positions and ordinary data. */
func TestManagedShellBuiltinOperands(t *testing.T) {
	for _, command := range []string{
		"eval", "eval --", "eval ''", "eval 'printf ok' ''", "trap -- '' EXIT",
		"mapfile -d -C -t lines", "mapfile -t -- timeout", "readarray -dC -n 2 lines",
		"mapfile -d '' -C printf -c1 lines", "command -v eval", "printf '%s' 'trap' 'setsid'",
		"jobs -p", "jobs -x grep timeout", "compgen -W 'timeout setsid' -- timeout",
		"jobs -x -- grep timeout", "jobs -- -x", "jobs -p -- \"$job\"",
		"compgen -P \"$prefix\" -- timeout", "mapfile -n \"$count\" -t lines",
		"bind -m emacs -x '\"\\C-k\":printf timeout'", "bind -q timeout",
		"complete -o filenames -C 'printf timeout' build", "compgen -P -C -A command timeout",
		"bash -c 'trap \"printf timeout\" EXIT'", "eval 'eval printf ok'",
	} {
		if !ManagedShellAllowed(command) {
			t.Errorf("rejected %q", command)
		}
	}
	for _, command := range []string{
		"eval -- 'printf ok;' \"$next\"", "eval {printf,setsid} ok", "trap -- \"$action\" EXIT",
		"eval \"\\\"setsid\\\" ./launch\"", "trap \"\\$handler\" EXIT", "eval \"\\$program ./launch\"",
		"mapfile -C", "mapfile -tC\"$callback\" lines", "readarray \"$flags\" 'printf ok &'",
		"readarray -d -C -tC 'setsid ./launch' lines", "mapfile -C printf -C 'timeout 1 ./launch'",
		"jobs -x setsid ./launch", "builtin jobs -x eval 'printf ok &'",
		"jobs -x -- setsid ./launch", "jobs \"$opts\" setsid ./launch", "jobs -xx timeout 5 ./launch",
		"mapfile -n $count lines", "compgen -P $prefix timeout",
		"bind -m emacs -x '\"\\C-k\":printf ok &'", "bind -x \"$binding\"",
		"builtin bind -x '\"\\C-k\":\"setsid ./launch\"'", "bind -x '\"a:b\":setsid ./launch'",
		"compgen -P prefix -C 'timeout 1 ./launch'", "command complete -C \"$callback\" build",
		"bash -c 'trap \"printf ok &\" EXIT'", "eval 'eval eval eval eval eval eval eval eval printf ok'",
	} {
		if ManagedShellAllowed(command) {
			t.Errorf("accepted %q", command)
		}
	}
}

func TestAssessShellRejectsRipgrepHelperExecutionOptions(t *testing.T) {
	workspace := t.TempDir()
	tests := []struct {
		name    string
		command string
	}{
		{name: "hostname executable attached", command: "rg --hostname-bin=./evil needle ."},
		{name: "hostname executable separate", command: "rg --hostname-bin ./evil needle ."},
		{name: "archive helpers long", command: "rg --search-zip needle ."},
		{name: "archive helpers short", command: "rg -z needle ."},
		{name: "archive helpers short cluster", command: "rg -nz needle ."},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			readOnly, _, parsed := AssessShell(tt.command, workspace, workspace)
			if !parsed {
				t.Fatalf("AssessShell(%q) parsed = false, want true", tt.command)
			}
			if readOnly {
				t.Fatalf("AssessShell(%q) readOnly = true, want false", tt.command)
			}
		})
	}
}

func TestAssessShellAllowsExplicitlyDisabledRipgrepArchiveSearch(t *testing.T) {
	workspace := t.TempDir()
	readOnly, _, parsed := AssessShell("rg --no-search-zip needle .", workspace, workspace)
	if !parsed || !readOnly {
		t.Fatalf("AssessShell() = readOnly %t, parsed %t; want true, true", readOnly, parsed)
	}
}

func TestAssessSynchronousShellRejectsDetachedSchedulerForms(t *testing.T) {
	commands := []struct {
		command     string
		synchronous bool
	}{
		{"go test ./...", true},
		{"ls -la", true},
		{"VAR=value go test ./...", false},
		{"PATH=/tmp/planted grep pattern .", false},
		{"LD_PRELOAD=/tmp/planted.so ls", false},
		{"declare -x PATH=/tmp/planted; grep pattern .", false},
		{"export PATH=/tmp/planted; grep pattern .", false},
		{"local PATH=/tmp/planted; grep pattern .", false},
		{"typeset -x PATH=/tmp/planted; grep pattern .", false},
		{"GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=diff.external GIT_CONFIG_VALUE_0=/tmp/planted git diff", false},
		{"GIT_EXTERNAL_DIFF=/tmp/planted git diff", false},
		{"sleep 1 &", false},
		{"set -m; sleep 1", false},
		{"script /dev/null sleep 1", false},
		{"nohup sleep 1", false},
		{"at now -f script.sh", false},
		{`"at" now -f script.sh`, false},
		{`'at' now`, false},
		{"/usr/bin/at now", false},
		{"./at now", false},
		{"/bin/bash -c 'sleep 1 &'", false},
		{"$(at now) x", false},
		{`"open" -a Terminal`, false},
		{"systemd-run --collect sleep 1", false},
		{"launchctl submit -l x -- sleep 1", false},
		{"schtasks /create /tn demo /tr calc", false},
		{"crontab -", false},
	}
	for _, item := range commands {
		t.Run(item.command, func(t *testing.T) {
			synchronous, parsed := AssessSynchronousShell(item.command)
			if !parsed {
				t.Fatalf("AssessSynchronousShell(%q) did not parse", item.command)
			}
			if synchronous != item.synchronous {
				t.Fatalf("AssessSynchronousShell(%q) = %v, want %v", item.command, synchronous, item.synchronous)
			}
		})
	}
}

func TestAssessSynchronousShellRejectsEscapeWrapperAndExpansionForms(t *testing.T) {
	rejected := []string{
		`\at now -f script.sh`,
		`\setsid sleep 1`,
		`/usr/bin/\at now`,
		`{a,}t now -f script.sh`,
		`a?t now`,
		`[a]t now`,
		"builtin eval 'payload'",
		"trap 'at now' EXIT",
		"nice at now",
		"timeout 5 at now",
		"stdbuf -o0 at now",
		"sudo at now",
		"xargs at now",
		"find . -name x -exec at now ;",
		"watch -n1 at now",
		"at/",
		`find . -e"x"ec grep pattern . ;`,
		"find . -exec nice at now ;",
		"taskset -c 0 setsid sleep 1000",
		"ionice -c 2 at now",
		"chrt -r 1 setsid sleep 1000",
		"script -qc 'setsid sleep 1000' /dev/null",
		"python3 -c 'print(1)'",
		"perl -e 'exit 0'",
		"node -e 'console.log(1)'",
		"awk '{print $1}' file",
		"xargs grep foo",
		"make deploy",
		`find . -maxdepth 1 -exec true \; -exec setsid sleep 5 {} \;`,
		"tcsh -c 'sleep 1'",
		"csh -c 'sleep 1'",
		"pythonw -c 'print(1)'",
		"pypy3 -c 'print(1)'",
		"julia script.jl",
		"busybox setsid sleep 5",
		"toybox setsid sleep 5",
		"gmake deploy",
		"bmake deploy",
		"wish script.tcl",
		"ghci script.hs",
		"sbcl --script script.lisp",
		"mksh -c 'setsid sleep 3600'",
		"mksh -c 'sleep 3600 &'",
		"yash -c 'setsid sleep 3600'",
		"oksh -c 'setsid sleep 3600'",
		"posh -c 'setsid sleep 3600'",
		"dtach -n sock sleep 3600",
		"abduco -A session sleep 3600",
		"java -jar app.jar",
		"jshell -q script.jsh",
		"ghc -e 'system \"setsid sleep 3600\"'",
		"runghc script.hs",
		"runhaskell script.hs",
		"guile -c '(system \"setsid sleep 3600\")'",
		"racket -e '(system \"setsid sleep 3600\")'",
		"clisp script.lisp",
		"dart run tool.dart",
		"elixir -e 'System.cmd \"setsid\" [\"sleep\", \"3600\"]'",
		"erl -eval 'os:cmd(\"setsid sleep 3600\").' -noshell",
		"escript script.erl",
		"git -c alias.x='!setsid sleep 3600' x",
		"git -calias.y='!setsid sleep 3600' y",
		"git --config-env=alias.z=status diff",
		"git difftool",
		"git -c diff.external=setsid status",
		"swift -e 'print(1)'",
		"jjs script.js",
		"irb",
		"erb template.erb",
		"scala script.scala",
		"kotlin script.kts",
		"groovy script.groovy",
		"clojure -M -e '(+ 1 2)'",
		"dotnet fsi script.fsx",
		"mono app.exe",
		"ts-node script.ts",
		"tsx script.tsx",
		"stack script.hs",
		"cabal run",
		"gdb -batch -ex 'shell setsid sleep 3600'",
		"lldb -b -o 'platform shell setsid sleep 3600'",
		"gnuplot -e 'system \"setsid sleep 3600\"'",
		"sqlite3 db.sqlite '.system setsid sleep 3600'",
		"vim -es '+!setsid sleep 3600' -c qa!",
		"nvim --headless '+!setsid sleep 3600' +qa",
		"emacs --batch --eval '(shell-command \"setsid sleep 3600\")'",
		"mysql -e 'system setsid sleep 3600'",
		"psql -c '\\! setsid sleep 3600'",
		"npm run build",
		"npx create-react-app x",
		"yarn build",
		"pnpm test",
		"ssh host 'setsid sleep 3600'",
		"autossh -M 0 host",
		"start-stop-daemon -b -x sleep",
		"xdg-open https://example.com",
		"gio open https://example.com",
		"scheme script.scm",
		"csi script.scm",
		"csc script.scm",
		"ccl script.lisp",
		"lisp script.lisp",
		"jrunscript -e 'x'",
		"ipython",
		"nu -c 'ls'",
		"osh -c 'ls'",
		"rc -c 'ls'",
		"es -c 'ls'",
		"vi -c '!setsid sleep 3600' file",
		"view -c '!setsid sleep 3600' file",
		"ex -s -c '!setsid sleep 3600' -c q! file",
		"rvim -c '!setsid sleep 3600' file",
		"flock /tmp/lock tmux new-session -d sleep 1000",
		"sshpass -p pw ssh host id",
		"proxychains4 ssh host id",
		"numactl --cpunodebind=0 tmux -d sleep 1000",
		"perf stat tmux -d sleep 1000",
		"firejail --private tmux -d sleep 1000",
		"bwrap --unshare-pid tmux -d sleep 1000",
		"systemd-nspawn -D / tmux -d sleep 1000",
		"byobu new-session -d sleep 1000",
		"zellij attach --create",
		"dvtm",
		"scp a.txt host:/tmp/",
		"sftp host",
		"rsync -e ssh a.txt host:/tmp/",
		"rsh host id",
		"mosh host -- true",
		"docker run --rm alpine sleep 1000",
		"podman run --rm alpine sleep 1000",
		"kubectl exec pod -- id",
		"crond",
		"anacron",
		"systemctl start foo",
		"brew services start nginx",
		"bash5 -c id",
		"bash-5.2 -c id",
		"dash0 -c id",
		"csh6 -c id",
		"tar --use-compress-program='python3 -c x' -cf out.tar /etc/hosts",
		"tar -I 'python3 -c x' -cf out.tar /etc/hosts",
		"tar -Ish -cf x.tar .",
		"tar -Ix -cf x.tar .",
		"tar --to-command=sh -cf x.tar .",
		"daemonize /bin/sleep 30",
		"chezscheme script.scm",
		"ocaml script.ml",
		"janet script.janet",
		"newlisp script.lsp",
		"gforth script.fs",
		"bsdtar --use-compress-program x -cf o.tar /etc/hosts",
		"cpio --to-command 'python3 -c x' -i",
		"gtar -I setsid -cf o.tar .",
		"tar -zIsh -cf o.tar .",
		"nc -e /bin/sh host 1234",
		"ncat --exec setsid host",
		"socat EXEC:setsid TCP:x",
		"sed -e 'x' f",
		"dc -e '!sh'",
		"lftp -e 'ls' host",
		"su -csh",
		"flock -csh l x",
		"script -qcat x",
		"gsort --compress-program setsid f",
		"gcpio --to-command setsid -i",
		"sort --compress-program 'python3 -c x' -o out file",
		"ssh-agent -s",
		"gpg-agent --daemon",
		"git status",
		"git log -p",
		"git -C /repo status",
		"git --exec-path",
		"kill -9 12345",
		"pkill -f sleeper",
		"killall sleep",
		"ash -c 'setsid sleep 91'",
		"pdksh -c 'sleep 5'",
		"lksh -c 'ls'",
		"sash -c 'ls'",
		"bbsh -c 'ls'",
		"sh.exe -c 'ls'",
		"parallel --nonall sleep 5",
		"prlimit --pid 1 :",
		"octave script.m",
		"xonsh script.xsh",
		"pwsh script.ps1",
		"Rscript script.R",
		"R -f script.R",
		"shopt -s expand_aliases",
		"python3.13t -c 'print(1)'",
		"julia-1.11 script.jl",
		"luajit script.lua",
		"nawk '{print}' file",
		"jruby script.rb",
		"powershell -Command Get-Date",
		"php-cgi script.php",
		"elvish script.elv",
		"find . $'\\x2dexec' sh -c 'setsid sleep 5' ;",
		"find . $'-exec' sh -c 'setsid sleep 5' ;",
		"gtimeout 5 sleep 1",
		"find . -name x -exec gtimeout 5 sleep 1 ;",
		"nice gtimeout 5 sleep 1",
		"genv gtimeout 5 sleep 1",
		"gnohup sleep 1",
		"genv gtimeout 5 sleep 1",
		"gfind . -name x -exec setsid sleep 5 ;",
		"gxargs at now",
		"doas timeout 5 sleep 1",
		"su root -c 'setsid sleep 5'",
		"chroot /tmp /usr/bin/timeout 5 sleep 1",
		"nsenter -t 1 timeout 5 sleep 1",
		"setpriv --reuid 0 timeout 5 sleep 1",
		"setarch -R timeout 5 sleep 1",
		"strace -f timeout 5 sleep 1",
		"caffeinate -i timeout 5 sleep 1",
		"runuser -u root timeout 5 sleep 1",
		"runcon system_u:r:cron_t:s0 setsid sleep 5",
		"gruncon system_u:r:cron_t:s0 setsid sleep 5",
		"unshare -f setsid sleep 5",
		"ltrace -f timeout 5 sleep 1",
		"valgrind timeout 5 sleep 1",
		"time -p timeout 5 sleep 1",
		"mapfile -C 'setsid sleep 5'",
		"readarray -e 'setsid sleep 5'",
		"arch -x86_64 screen -dm session 'setsid sleep 5'",
		"arch -arm64 at now",
		"timeout 300 go test ./...",
		"timeout 5 grep pattern file",
		"SUDO at now",
		"NICE python3 -c 'print(1)'",
		"FIND . -exec sh -c 'setsid sleep 5' ;",
		"find . \"$(echo -exec)\" sh -c 'setsid sleep 5' ;",
		"ksh93 script.ksh",
		"zsh-5.9 -c 'sleep 1'",
		"octave-cli script.m",
		"wish8.6 script.tcl",
		"ghci-9.4 script.hs",
		"pwsh-preview -Command Get-Date",
		`find . {,-exec} python3 -c 'import os;os.setsid()' ;`,
		"find . *(-exec) sh -c 'setsid sleep 5' ;",
	}
	accepted := []string{
		"go test ./...",
		"find . -name '*.go'",
		"nice -n 5 grep -r pattern .",
		"gnice sleep 1",
		"gstdbuf -o0 cat file",
		"arch -x86_64 ls -la",
		"sudo -l",
		"watch ls",
		"stdbuf -o0 cat file",
		"tar -cf out.tar notes/",
		"fakeroot chown root f",
		"proot sleep 5",
		"faketime -f +1d sleep 5",
		"LC_ALL=C sort",
		"NO_COLOR=1 go test ./...",
	}
	for _, command := range rejected {
		t.Run("reject "+command, func(t *testing.T) {
			if synchronous, parsed := AssessSynchronousShell(command); !parsed || synchronous {
				t.Fatalf("AssessSynchronousShell(%q) = %v, want rejected", command, synchronous)
			}
		})
	}
	for _, command := range accepted {
		t.Run("accept "+command, func(t *testing.T) {
			if synchronous, parsed := AssessSynchronousShell(command); !parsed || !synchronous {
				t.Fatalf("AssessSynchronousShell(%q) = %v, want accepted", command, synchronous)
			}
		})
	}
}

/* TestAssessShellRejectsFindWritePrimaries pins the read-only classification
 * of the GNU find primaries that write their report to a file: -fls belongs
 * to the same rejected class as -fprint, -fprint0, and -fprintf. */
func TestAssessShellRejectsFindWritePrimaries(t *testing.T) {
	workspace := t.TempDir()
	for _, command := range []string{
		"find . -fls pwn.txt",
		"find . -name x -fls pwn.txt",
		`find . \-fls pwn.txt`,
		"find . \\-delete",
		"find . -fprint pwn.txt",
		"find . -fprint0 pwn.txt",
		"find . -fprintf pwn.txt %p\\n",
	} {
		readOnly, _, parsed := AssessShell(command, workspace, workspace)
		if !parsed {
			t.Fatalf("AssessShell(%q) parsed = false, want true", command)
		}
		if readOnly {
			t.Fatalf("AssessShell(%q) readOnly = true, want false", command)
		}
	}
}
