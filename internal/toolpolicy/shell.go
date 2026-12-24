package toolpolicy

import (
	"strings"

	"mvdan.cc/sh/v3/syntax"
)

// AssessShell classifies a shell command and reports whether it parsed.
func AssessShell(command, workspace, cwd string) (readOnly bool, risk Risk, parsed bool) {
	parser := syntax.NewParser()
	file, err := parser.Parse(strings.NewReader(command), "")
	if err != nil {
		return false, RiskHigh, false
	}

	readOnly = true
	risk = RiskMedium
	sawCall := false
	syntax.Walk(file, func(node syntax.Node) bool {
		switch n := node.(type) {
		case *syntax.Stmt:
			if n.Background || n.Coprocess {
				readOnly = false
			}
		case *syntax.Redirect, *syntax.ProcSubst, *syntax.CmdSubst, *syntax.ArithmExp:
			readOnly = false
		case *syntax.CallExpr:
			sawCall = true
			if !readOnlyCall(n, workspace, cwd) {
				readOnly = false
			}
			if len(n.Args) == 0 {
				return true
			}
			name := strings.ToLower(literalWord(n.Args[0]))
			switch name {
			case "rm", "sudo", "chmod", "chown":
				risk = RiskCritical
			case "curl":
				if risk != RiskCritical {
					risk = RiskHigh
				}
			case "git":
				if len(n.Args) > 1 {
					subcommand := strings.ToLower(literalWord(n.Args[1]))
					if (subcommand == "push" || subcommand == "commit") && risk != RiskCritical {
						risk = RiskHigh
					}
				}
			}
		default:
			if _, command := node.(syntax.Command); command {
				if _, binary := node.(*syntax.BinaryCmd); !binary {
					readOnly = false
				}
			}
		}
		return true
	})
	if !sawCall {
		readOnly = false
	}
	if readOnly {
		risk = RiskLow
	}
	return readOnly, risk, true
}

// AssessSynchronousShell reports whether a complete shell parse excludes
// background, detach, process-substitution, and nested interpreter forms.
// The verdict is name-based: it proves the process-group hygiene of the
// programs it knows, and cannot prove anything about an untrusted payload a
// known program executes or an arbitrary binary the workspace contains — a
// freshly written script is exactly as opaque as any accepted program name.
func AssessSynchronousShell(command string) (synchronous bool, parsed bool) {
	return assessShellLifetime(command, shellPolicy{child: true})
}

/*
ManagedShellAllowed rejects explicit background syntax and known launchers
at command positions, including programs forwarded by recognized wrappers.
File names, search patterns and other data remain subject to ordinary tool
permissions. Name checks cannot establish what an arbitrary binary will do.
*/
func ManagedShellAllowed(command string) bool {
	allowed, parsed := assessShellLifetime(command, shellPolicy{managed: true})
	return allowed && parsed
}

/*
AssessServiceChildShell carries the stricter child rules into every script
and forwarded program inspected by the managed service policy.
*/
func AssessServiceChildShell(command string) (bool, bool) {
	return assessShellLifetime(command, shellPolicy{managed: true, child: true})
}

/* Pass the policy by value so a nested command cannot change its siblings. */
type shellPolicy struct {
	managed, child bool
	depth          int
	input          shellInput
}

func (p shellPolicy) nested() shellPolicy {
	p.depth++
	return p
}

func assessShellLifetime(command string, policy shellPolicy) (synchronous bool, parsed bool) {
	file, err := syntax.NewParser(syntax.Variant(syntax.LangBash)).Parse(strings.NewReader(command), "")
	if err != nil {
		return false, false
	}
	allowed, sawCommand := checkShellNodes(file, policy)
	return allowed && sawCommand, true
}

/* checkShellNodes inspects commands in either a complete script or a word being expanded. */
func checkShellNodes(tree syntax.Node, policy shellPolicy) (synchronous, sawCommand bool) {
	synchronous = true
	var inputs []shellInput
	var pipes map[*syntax.Stmt]*syntax.Stmt
	syntax.Walk(tree, func(node syntax.Node) bool {
		if node == nil {
			policy.input = inputs[len(inputs)-1]
			inputs = inputs[:len(inputs)-1]
			return true
		}
		inputs = append(inputs, policy.input)
		switch n := node.(type) {
		case *syntax.BinaryCmd:
			if n.Op == syntax.Pipe || n.Op == syntax.PipeAll {
				if pipes == nil {
					pipes = make(map[*syntax.Stmt]*syntax.Stmt)
				}
				pipes[n.Y] = n.X
			}
		case *syntax.Stmt:
			if left := pipes[n]; left != nil {
				policy.input = shellInput{pipe: left}
			}
			policy.input = policy.input.redirect(n.Redirs)
			if n.Background || n.Coprocess {
				synchronous = false
			}
		case *syntax.ProcSubst:
			synchronous = false
		case *syntax.CoprocClause:
			synchronous = false
		case *syntax.TestClause:
			/* Bash parses [[ ... ]] as a conditional command without a CallExpr.
			Continue walking its operands to check nested commands. */
			if !policy.child {
				sawCommand = true
			}
		case *syntax.DeclClause:
			if !policy.child {
				break
			}
			// declare, export, typeset, and local set arbitrary environment
			// state — including PATH, which decides what every later command
			// word resolves to — so no declaration can be proven synchronous.
			synchronous = false
		case *syntax.CallExpr:
			sawCommand = true
			if policy.child && len(n.Assigns) > 0 && !inertAssignments(n.Assigns) {
				// An assignment prefix could name PATH, a loader variable, or
				// a tool's own configuration channel, any of which changes
				// what the command executes, so only provably inert names
				// pass.
				synchronous = false
				break
			}
			if policy.managed {
				if !managedInvocation(n.Args, policy) {
					synchronous = false
				}
			} else if len(n.Args) == 0 || !synchronousInvocation(n) {
				synchronous = false
			}
		}
		return true
	})
	return synchronous, sawCommand
}

/*
managedInvocation checks literal launchers and the commands they forward.
A lone "[" names the test builtin, so distinguish it from a glob before
stripping any directory that might itself contain a pattern.
The child profile separately prohibits whole interpreter families and Git.
*/
func managedInvocation(args []*syntax.Word, policy shellPolicy) bool {
	if len(args) == 0 {
		return !policy.child
	}
	if policy.child && !synchronousInvocation(&syntax.CallExpr{Args: args}) {
		return false
	}
	program := runtimeStaticText(args[0])
	if program == "[" {
		return true
	}
	name := strings.ToLower(baseCommandName(program))
	if name == "" || wordBraceOrGlobProne(args[0]) || detachedLauncher(name) {
		return false
	}
	args = args[1:]
	switch strings.TrimRight(name, "0123456789.") {
	case "bash", "rbash", "sh", "ash", "dash", "ksh", "mksh", "oksh", "lksh", "pdksh", "rksh", "posh", "yash", "zsh", "csh", "tcsh", "fish":
		return managedShellOptions(args, policy)
	}
	switch name {
	case "set":
		policy.input = shellInput{}
		return managedShellOptions(args, policy)
	case "source", ".":
		if len(args) > 0 && shellStdinPath(runtimeStaticText(args[0])) {
			return policy.input.allowed(policy)
		}
		return true
	case "find", "gfind":
		return managedFindCommands(args, policy)
	case "eval", "trap":
		return managedBuiltinAction(name, args, policy)
	case "watch":
		argv, direct, ok := watchOperands(args)
		if !ok || len(argv) == 0 {
			return false
		}
		if direct {
			return policy.depth < 8 && managedInvocation(argv, policy.nested())
		}
		return managedJoinedScript(argv, policy)
	case "mapfile", "readarray", "complete", "compgen", "bind", "jobs":
		return managedBuiltinOptions(name, args, policy)
	case "env", "genv", "exec", "command", "builtin", "xargs", "gxargs", "prlimit":
	default:
		if wrapperExecFlags[name] != nil {
			return managedFileOptions(name, args, policy)
		}
		if !wrapperCommands[name] {
			return true
		}
	}
	forwarded, ok := forwardedCommand(name, args, policy)
	return ok && (len(forwarded) == 0 || policy.depth < 8 && managedInvocation(forwarded, policy.nested()))
}

/*
managedBuiltinAction follows Bash's second parse. eval joins all its
operands with a space. trap executes only its action, leaving the signal
names as data. An empty action ignores the signal and a dash resets it.
*/
func managedBuiltinAction(name string, args []*syntax.Word, policy shellPolicy) bool {
	if len(args) > 0 && runtimeStaticText(args[0]) == "--" {
		args = args[1:]
	}
	if len(args) == 0 {
		return true
	}
	if name == "trap" {
		action, known := staticShellWord(args[0], true)
		if !known {
			return false
		}
		if len(args) == 1 || action == "" || action == "-" || action == "-p" || action == "-l" {
			return true
		}
		return managedCommandString(action, policy)
	}
	return managedJoinedScript(args, policy)
}

/* Both eval and default watch reconstruct shell input by joining argument values with spaces. */
func managedJoinedScript(args []*syntax.Word, policy shellPolicy) bool {
	var script strings.Builder
	for i, arg := range args {
		text, known := staticShellWord(arg, true)
		if !known {
			return false
		}
		if i != 0 {
			script.WriteByte(' ')
		}
		script.WriteString(text)
	}
	return strings.Trim(script.String(), " \t\n") == "" || managedCommandString(script.String(), policy)
}

/*
managedBuiltinOptions checks callbacks and key bindings as shell strings.
jobs -x instead forwards an argument vector after its options. A value
consumes the rest of its cluster or the next word, even if it resembles
another option.
*/
func managedBuiltinOptions(name string, args []*syntax.Word, policy shellPolicy) bool {
	var valueOptions string
	switch name {
	case "mapfile", "readarray":
		valueOptions = "dnOsuCc"
	case "complete", "compgen":
		valueOptions = "oAGWPSXFCV"
	case "bind":
		valueOptions = "mfqurx"
	}
	forward := false
	for len(args) > 0 {
		flag, known := staticShellWord(args[0], true)
		if !known {
			return false
		}
		if !strings.HasPrefix(flag, "-") || flag == "-" {
			break
		}
		args = args[1:]
		if flag == "--" {
			break
		}
		if name == "jobs" {
			forward = forward || strings.Contains(flag, "x")
			continue
		}
		i := strings.IndexAny(flag, valueOptions)
		if i < 0 {
			continue
		}
		value := flag[i+1:]
		if value == "" {
			if len(args) == 0 {
				return false
			}
			value, known = staticShellWord(args[0], true)
			if !known && !quotedBuiltinData(args[0]) {
				return false
			}
			args = args[1:]
		}
		switch flag[i] {
		case 'W':
			if !known || !managedCompletionWords(value, policy) {
				return false
			}
		case 'C':
			if !known || !managedCommandString(value, policy) {
				return false
			}
		case 'x':
			if !known || !managedKeyBinding(value, policy) {
				return false
			}
		}
	}
	return !forward || len(args) > 0 && policy.depth < 8 && managedInvocation(args, policy.nested())
}

/*
Bash expands a completion word list again, including substitutions inside
the supplied text. Inspect expansions without interpreting ordinary words
as command names or a leading hash as a script comment.
*/
func managedCompletionWords(value string, policy shellPolicy) bool {
	if value == "" {
		return true
	}
	if policy.depth >= 8 || strings.Contains(value, "<(") || strings.Contains(value, ">(") {
		return false
	}
	word, err := syntax.NewParser().Document(strings.NewReader(value))
	if err != nil || word == nil {
		return false
	}
	allowed, _ := checkShellNodes(word, policy.nested())
	return allowed
}

/* quotedBuiltinData permits variable data only when expansion preserves the option boundary. */
func quotedBuiltinData(word *syntax.Word) bool {
	if len(word.Parts) != 1 {
		return false
	}
	q, ok := word.Parts[0].(*syntax.DblQuoted)
	if !ok || q.Dollar {
		return false
	}
	for _, part := range q.Parts {
		if p, ok := part.(*syntax.ParamExp); ok && (p.Param.Value == "@" || p.Index != nil || p.Excl || p.Exp != nil) {
			return false
		}
	}
	return true
}

/* managedKeyBinding separates the quoted key sequence from bind -x's optionally quoted shell command. */
func managedKeyBinding(binding string, policy shellPolicy) bool {
	key, ok := strings.CutPrefix(strings.TrimSpace(binding), "\"")
	if !ok {
		return false
	}
	_, rest, ok := strings.Cut(key, "\"")
	if !ok {
		return false
	}
	action, ok := strings.CutPrefix(strings.TrimSpace(rest), ":")
	if !ok {
		return false
	}
	action = strings.TrimSpace(action)
	if strings.HasPrefix(action, "\"") {
		action, ok = strings.CutSuffix(action[1:], "\"")
	}
	return ok && managedCommandString(action, policy)
}

/*
managedFileOptions checks programs supplied to archive and sort utilities.
These utilities never forward an ordinary positional operand as a command.
A short option taking a value consumes the rest of its cluster, so -cIprog
selects a compressor while -cfIprog names the archive.
*/
func managedFileOptions(name string, args []*syntax.Word, policy shellPolicy) bool {
	flags := wrapperExecFlags[name]
	for len(args) > 0 {
		word, known := staticShellWord(args[0], false)
		if !known && strings.HasPrefix(word, "-") {
			return false
		}
		args = args[1:]
		if word == "--" {
			break
		}
		option, value, attached := strings.Cut(word, "=")
		if flags["-I"] && strings.HasPrefix(word, "-") && !strings.HasPrefix(word, "--") {
			if i := strings.IndexAny(word, "bCfFILNTXg"); i >= 0 {
				option, value, attached = "-"+word[i:i+1], word[i+1:], i+1 < len(word)
			}
		}
		if !flags[option] {
			continue
		}
		if !attached {
			if len(args) == 0 {
				return false
			}
			value, known = staticShellWord(args[0], true)
			if !known {
				return false
			}
			args = args[1:]
		}
		if !managedCommandString(value, policy) {
			return false
		}
	}
	return true
}

/* managedFindCommands checks each execution clause without treating search patterns as commands. */
func managedFindCommands(args []*syntax.Word, policy shellPolicy) bool {
	for i := 0; i < len(args); i++ {
		switch runtimeStaticText(args[i]) {
		case "-exec", "-execdir", "-ok", "-okdir":
			start := i + 1
			for i = start; i < len(args); i++ {
				if word := runtimeStaticText(args[i]); word == ";" || word == "+" {
					break
				}
			}
			if policy.depth >= 8 || !managedInvocation(args[start:i], policy.nested()) {
				return false
			}
		}
	}
	return true
}

/*
detachedLauncher identifies programs that change process groups, leave
work running in another session, or ask an external service to start it.
GNU timeout creates its own group even for a foreground payload.
*/
func detachedLauncher(name string) bool {
	switch name {
	case "setsid", "nohup", "gnohup", "disown", "bg", "daemon", "daemonize", "start-stop-daemon",
		"timeout", "gtimeout", "script", "screen", "tmux", "dtach", "byobu", "abduco", "zellij", "dvtm",
		"launchctl", "systemd-run", "at", "batch", "anacron", "crond", "crontab", "schtasks",
		"open", "xdg-open", "ssh-agent", "gpg-agent":
		return true
	}
	return false
}

/*
wrapperValueOptions lists options that consume the following word when
their value is not attached. A short option may end a cluster, as in
xargs -0n 2. Long options with optional values take them after '=' only.
*/
var wrapperValueOptions = map[string]struct{ short, long string }{
	"xargs":          {"adEIJLnPRSs", "arg-file delimiter max-args max-chars max-procs process-slot-var"},
	"stdbuf":         {"ioe", "input output error"},
	"sudo":           {"CDghpRrtTUu", "close-from chdir group host prompt chroot role type command-timeout other-user user"},
	"doas":           {"Cu", ""},
	"su":             {"gGs", "group supp-group shell whitelist-environment"},
	"runuser":        {"guGs", "group user supp-group shell whitelist-environment"},
	"runcon":         {"rult", "role user range type"},
	"flock":          {"Ew", "conflict-exit-code timeout wait"},
	"ionice":         {"cnPpu", "class classdata pid pgid uid"},
	"chrt":           {"DTP", "sched-deadline sched-runtime sched-period"},
	"nsenter":        {"tGS", "target setgid setuid"},
	"setpriv":        {"", "reuid regid ruid rgid euid egid groups inheritable-caps ambient-caps bounding-set securebits pdeathsig"},
	"caffeinate":     {"tw", ""},
	"time":           {"fo", "format output"},
	"systemd-nspawn": {"DiMu", "directory image machine user"},
	"strace":         {"aebEIoOpsu", "output string-limit user"},
	"ltrace":         {"aeFolpsu", ""},
	"sshpass":        {"dfpP", ""},
	"proxychains":    {"f", ""},
	"proxychains4":   {"f", ""},
	"numactl":        {"CimNp", "physcpubind interleave membind cpunodebind preferred"},
	"proot":          {"bikqrRwS", "bind change-id kernel-release qemu rootfs cwd pwd"},
	"prlimit":        {"op", "output pid"},
}

/* wrapperOptionArity counts the separate operands consumed by one wrapper option. */
func wrapperOptionArity(name, option string) int {
	if name == "arch" && (option == "-arch" || option == "-e" || option == "-d") {
		return 1
	}
	if name == "bwrap" {
		switch option {
		case "--bind", "--ro-bind", "--dev-bind", "--symlink", "--setenv", "--file", "--bind-data", "--ro-bind-data":
			return 2
		case "--chdir", "--dir", "--tmpfs", "--dev", "--proc", "--unsetenv", "--uid", "--gid":
			return 1
		}
	}
	options := wrapperValueOptions[name]
	if strings.HasPrefix(option, "--") {
		for flag := range strings.FieldsSeq(options.long) {
			if option[2:] == flag {
				return 1
			}
		}
	} else if i := strings.IndexAny(option[1:], options.short); i >= 0 && i == len(option)-2 {
		return 1
	}
	return 0
}

/* forwardedCommand separates launcher options and environment assignments from the actual program and its arguments. */
func forwardedCommand(name string, args []*syntax.Word, policy shellPolicy) ([]*syntax.Word, bool) {
	switch name {
	case "gxargs", "gstdbuf", "gruncon":
		name = name[1:]
	}
	env := name == "env" || name == "genv"
	scriptWrapper := name == "su" || name == "runuser" || name == "flock"
	skipOperand := false
	switch name {
	case "chroot", "chrt", "faketime", "flock", "perf", "runcon", "su", "runuser", "taskset":
		skipOperand = true
	case "setarch":
		skipOperand = len(args) > 0 && !strings.HasPrefix(runtimeStaticText(args[0]), "-")
	}
	for len(args) > 0 {
		word, known := staticShellWord(args[0], false)
		if !known && strings.HasPrefix(word, "-") {
			return nil, false
		}
		if !strings.HasPrefix(word, "-") {
			if skipOperand {
				skipOperand, args = false, args[1:]
				continue
			}
			break
		}
		args = args[1:]
		if word == "--" {
			break
		}
		option := word
		if !strings.HasPrefix(word, "--") {
			switch name {
			case "env", "genv":
				option = "-" + strings.TrimLeft(word[1:], "i0v")
			case "exec":
				option = "-" + strings.TrimLeft(word[1:], "cl")
			case "su", "runuser":
				option = "-" + strings.TrimLeft(word[1:], "lmfpP")
			case "flock":
				option = "-" + strings.TrimLeft(word[1:], "sxenuoF")
			}
		}
		switch {
		case env && (strings.HasPrefix(option, "--split-string") || strings.HasPrefix(option, "-S")):
			return nil, false
		case env && (option == "-u" || option == "--unset" || option == "-C" || option == "--chdir" || option == "--argv0" || option == "-a" || option == "-P"),
			name == "exec" && option == "-a",
			(name == "nice" || name == "gnice") && (option == "-n" || option == "--adjustment"):
			if len(args) == 0 {
				return nil, false
			}
			args = args[1:]
		case name == "command" && strings.ContainsAny(word, "vV"):
			return nil, true
		case scriptWrapper && (option == "-c" || option == "--command" || option == "--session-command"):
			return nil, managedScriptOperand(args, policy)
		case scriptWrapper && strings.HasPrefix(option, "-c"):
			return nil, managedCommandString(option[2:], policy)
		case scriptWrapper && (strings.HasPrefix(option, "--command=") || strings.HasPrefix(option, "--session-command=")):
			_, script, _ := strings.Cut(option, "=")
			return nil, managedCommandString(script, policy)
		default:
			if name == "runcon" || name == "runuser" && (strings.HasPrefix(option, "-u") || option == "--user" || strings.HasPrefix(option, "--user=")) {
				skipOperand = false
			}
			n := wrapperOptionArity(name, option)
			if n > len(args) {
				return nil, false
			}
			args = args[n:]
		}
	}
	if skipOperand && len(args) > 0 {
		args = args[1:]
	}
	for (env || name == "sudo") && len(args) > 0 && environmentAssignment(args[0]) {
		args = args[1:]
	}
	return args, true
}

/* environmentAssignment accepts a quoted variable value when the literal assignment prefix cannot disappear. */
func environmentAssignment(word *syntax.Word) bool {
	if text := runtimeStaticText(word); text != "" {
		return strings.Contains(text, "=")
	}
	if len(word.Parts) != 2 {
		return false
	}
	prefix, literal := word.Parts[0].(*syntax.Lit)
	_, quoted := word.Parts[1].(*syntax.DblQuoted)
	return literal && quoted && strings.Contains(prefix.Value, "=")
}

/*
managedShellOptions consumes option operands before finding the -c script.
Shell job control assigns a new process group even to foreground jobs.
*/
func managedShellOptions(args []*syntax.Word, policy shellPolicy) bool {
	command, stdin := false, false
	for len(args) > 0 {
		flag := runtimeStaticText(args[0])
		if flag == "" || wordBraceOrGlobProne(args[0]) {
			return false
		}
		if flag[0] != '-' && flag[0] != '+' {
			break
		}
		args = args[1:]
		if flag == "--" || flag == "-" {
			break
		}
		if strings.HasPrefix(flag, "--") {
			if flag == "--command" {
				return managedScriptOperand(args, policy)
			}
			if script, ok := strings.CutPrefix(flag, "--command="); ok {
				return managedCommandString(script, policy)
			}
			if flag == "--rcfile" || flag == "--init-file" {
				if len(args) == 0 {
					return false
				}
				args = args[1:]
			}
			continue
		}
		for _, option := range flag[1:] {
			switch option {
			case 'c':
				command = true
			case 's':
				stdin = true
			case 'm':
				if flag[0] == '-' {
					return false
				}
			case 'o', 'O':
				if len(args) == 0 {
					return !command
				}
				value := runtimeStaticText(args[0])
				if value == "" || (flag[0] == '-' && strings.EqualFold(value, "monitor")) {
					return false
				}
				args = args[1:]
			}
		}
	}
	if command {
		return managedScriptOperand(args, policy)
	}
	if stdin || len(args) == 0 || shellStdinPath(runtimeStaticText(args[0])) {
		return policy.input.allowed(policy)
	}
	return true
}

/* managedScriptOperand checks exactly the argument the inner shell receives. */
func managedScriptOperand(args []*syntax.Word, policy shellPolicy) bool {
	if len(args) == 0 {
		return false
	}
	script, known := staticShellWord(args[0], true)
	return known && managedCommandString(script, policy)
}

/* managedCommandString applies the same bounded shell check to an explicit command string. */
func managedCommandString(command string, policy shellPolicy) bool {
	if policy.depth >= 8 {
		return false
	}
	allowed, parsed := assessShellLifetime(command, policy.nested())
	return allowed && parsed
}

/*
shellInput tracks a redirection or pipeline on the current statement, including
a surrounding block. Only an interpreter that reads its script here needs the
contents. Commands taking ordinary data keep their usual permission checks.
*/
type shellInput struct {
	doc  *syntax.Redirect
	pipe *syntax.Stmt
}

func (in shellInput) redirect(redirs []*syntax.Redirect) shellInput {
	for _, r := range redirs {
		if r.N != nil && r.N.Value != "0" {
			continue
		}
		switch r.Op {
		case syntax.Hdoc, syntax.DashHdoc, syntax.WordHdoc:
			in = shellInput{doc: r}
		case syntax.RdrIn, syntax.RdrInOut, syntax.DplIn:
			in = shellInput{}
		}
	}
	return in
}

func shellStdinPath(path string) bool {
	return path == "-" || path == "/dev/stdin" || path == "/dev/fd/0" || path == "/proc/self/fd/0"
}

func (in shellInput) allowed(policy shellPolicy) bool {
	if in.doc == nil && in.pipe == nil {
		return true
	}
	script, known := in.script()
	if !known {
		return false
	}
	policy.input = shellInput{}
	return strings.TrimSpace(script) == "" || managedCommandString(script, policy)
}

/* A here-document keeps literal backslashes if its delimiter was quoted. */
func (in shellInput) script() (string, bool) {
	if in.pipe != nil {
		return pipeScript(in.pipe)
	}
	r := in.doc
	if r.Op == syntax.WordHdoc {
		return staticShellWord(r.Word, true)
	}
	if r.Hdoc == nil {
		return "", true
	}
	body := r.Hdoc.Lit()
	if body == "" && len(r.Hdoc.Parts) > 0 {
		return "", false
	}
	if stop := r.Word.Lit(); stop != "" && !strings.Contains(stop, "\\") {
		body = heredocEscapes.Replace(body)
	}
	if r.Op == syntax.DashHdoc {
		lines := strings.Split(body, "\n")
		for i, line := range lines {
			lines[i] = strings.TrimLeft(line, "\t")
		}
		body = strings.Join(lines, "\n")
	}
	return body, true
}

var heredocEscapes = strings.NewReplacer("\\$", "$", "\\\x60", "\x60", "\\\\", "\\", "\\\n", "")

/* Only a known, literal producer can supply a reviewable piped script. */
func pipeScript(left *syntax.Stmt) (string, bool) {
	call, ok := left.Cmd.(*syntax.CallExpr)
	if !ok || len(call.Args) == 0 {
		return "", false
	}
	name := baseCommandName(runtimeStaticText(call.Args[0]))
	args := call.Args[1:]
	if name == "cat" && len(args) == 0 {
		in := (shellInput{}).redirect(left.Redirs)
		if in.doc != nil {
			return in.script()
		}
	}
	var words []string
	for _, arg := range args {
		word, known := staticShellWord(arg, true)
		if !known {
			return "", false
		}
		words = append(words, word)
	}
	switch name {
	case "echo":
		text := strings.Join(words, " ")
		return text, !strings.HasPrefix(text, "-") && !strings.Contains(text, "\\")
	case "printf":
		if len(words) == 1 && !strings.ContainsAny(words[0], "%\\") {
			return words[0], true
		}
		if len(words) > 0 {
			switch words[0] {
			case "%s":
				return strings.Join(words[1:], ""), true
			case "%s\\n", "%s\n":
				return strings.Join(words[1:], "\n"), true
			}
		}
	}
	return "", false
}

// inertAssignments reports whether every assignment prefix names a variable
// that cannot change what the command resolves or executes: locale, terminal
// geometry, and color selection. Everything else fails closed.
func inertAssignments(assigns []*syntax.Assign) bool {
	for _, assign := range assigns {
		if assign.Name == nil {
			return false
		}
		name := strings.ToLower(assign.Name.Value)
		switch {
		case name == "columns", name == "lines", name == "no_color",
			name == "term", name == "tz", name == "lang":
		case strings.HasPrefix(name, "lc_"):
		default:
			return false
		}
	}
	return true
}

// synchronousInvocation reports whether one simple command provably stays
// inside the supervised process group for its whole lifetime: the command
// word must be a plain literal naming a synchronous program, and a wrapper
// that executes another program named in its arguments must name a provably
// synchronous one.
func synchronousInvocation(call *syntax.CallExpr) bool {
	if !synchronousCommandName(call.Args[0]) {
		return false
	}
	command := strings.ToLower(baseCommandName(literalWord(call.Args[0])))
	if command == "set" {
		return managedShellOptions(call.Args[1:], shellPolicy{managed: true})
	}
	if command == "git" {
		// Git executes repository-planted configuration programs — textconv
		// filters declared by .gitattributes, the fsmonitor daemon, hooks —
		// so no subcommand of an inspected-for tree can be proven
		// synchronous. The read-only tool keeps its own vetted git
		// classification.
		return false
	}
	if !wrapperCommands[command] {
		return true
	}
	if command == "find" || command == "gfind" {
		return findExecWordsAreSynchronous(call.Args)
	}
	// The remaining wrappers take the executed program from their arguments.
	// A word that is not a plain literal could name any program, and the
	// gate fails closed, so every argument must be a plain literal none of
	// which names a detached or scheduler program. A few wrappers take the
	// executed program through a named flag instead of a positional word, so
	// their execution flags are rejected outright.
	for _, arg := range call.Args[1:] {
		text := runtimeStaticText(arg)
		if text != "" {
			if wrapperExecFlagForbidden(command, text) {
				return false
			}
			if !wrapperClusterValueSynchronous(command, text) {
				return false
			}
		}
		if !synchronousProgramWord(arg) {
			return false
		}
	}
	return true
}

/* wrapperClusterValueSynchronous screens the value a bundled short-flag
 * cluster hands to the executed program: tar -zIsh executes sh, su -csh
 * executes sh. The value is the cluster remainder after the execution
 * letter, and it faces the same program screening as a positional word. */
func wrapperClusterValueSynchronous(command string, text string) bool {
	letter, ok := wrapperExecFlagLetters[command]
	if !ok || len(text) < 3 || text[0] != '-' || text[1] == '-' {
		return true
	}
	index := strings.Index(text[1:], letter)
	if index < 0 {
		return true
	}
	value := text[2+index:]
	if value == "" {
		return true
	}
	return programWordText(strings.ToLower(value))
}

// wrapperExecFlagLetters lists, per wrapper, the short option letter whose
// value is a program to execute.
var wrapperExecFlagLetters = map[string]string{
	"flock": "c", "su": "c", "tar": "I",
}

/* wrapperExecFlagForbidden reports whether one argument word names or binds
 * an execution flag of the wrapper. A long flag binds its value with an
 * equals sign, and a short flag bundles the value directly onto itself —
 * tar -Ish executes sh — so short flags match every spelling that starts
 * with them. */
func wrapperExecFlagForbidden(command string, text string) bool {
	for flag := range wrapperExecFlags[command] {
		if strings.HasPrefix(flag, "--") {
			if text == flag || strings.HasPrefix(text, flag+"=") {
				return true
			}
			continue
		}
		if strings.HasPrefix(text, flag) {
			return true
		}
	}
	return false
}

// wrapperExecFlags lists, per wrapper, the flags whose value is a program to
// execute. A positional argument reaches the argument screening, but these
// values would hide behind a flag name, so the flag itself is denied. The
// match is case-sensitive: tar's -I names the compression program while -i
// ignores zero blocks.
var wrapperExecFlags = map[string]map[string]bool{
	"tar": {
		"-I": true, "--to-command": true, "--use-compress-program": true,
	},
	"bsdtar": {
		"--to-command": true, "--use-compress-program": true,
	},
	"cpio": {
		"--to-command": true,
	},
	"gcpio": {
		"--to-command": true,
	},
	"gsort": {
		"--compress-program": true,
	},
	"gtar": {
		"-I": true, "--to-command": true, "--use-compress-program": true,
	},
	"sort": {
		"--compress-program": true,
	},
}

// wrapperCommands lists commands that execute another program named in their
// arguments, so a detached or scheduler command smuggled into the arguments
// escapes the killed process group exactly as if named directly. busybox and
// toybox are multi-call binaries whose first argument names the program.
var wrapperCommands = map[string]bool{
	"arch": true, "bsdtar": true, "bwrap": true, "busybox": true,
	"caffeinate": true, "chroot": true, "chrt": true, "cpio": true,
	"doas": true, "fakeroot": true, "faketime": true, "firejail": true,
	"find": true, "flock": true, "gcpio": true, "gfind": true, "gnice": true,
	"gruncon": true, "gstdbuf": true, "ionice": true, "ltrace": true,
	"nice": true, "nsenter": true, "numactl": true,
	"perf": true, "proot": true, "proxychains": true,
	"proxychains4": true, "runcon": true,
	"runuser": true, "setarch": true, "setpriv": true,
	"gsort": true, "gtar": true, "socat": true, "sort": true, "sshpass": true, "strace": true, "sudo": true,
	"stdbuf": true,
	"su":     true, "systemd-nspawn": true, "tar": true, "taskset": true, "time": true,
	"toybox": true, "unshare": true, "valgrind": true, "watch": true,
}

// interpreterNamePrefixes lists interpreter and shell families whose
// versioned or variant binaries (python3.12, python3.13t, perl5, pypy3,
// php-cgi, ksh93, zsh-5.9, ghci-9.4, octave-cli, wish8.6, pwsh-preview)
// resolve to the same arbitrary-code capability, which includes detaching
// from the process group, so no such form can be proven synchronous. The
// match is prefix-only on purpose: suffix spellings are unbounded, while the
// cost of a false positive is one rejected command in a conservative gate.
// Short generic names (sh, env, open, trap) stay exact matches in
// childRestrictedCommands so unrelated words sharing the prefix stay usable.
var interpreterNamePrefixes = []string{
	"awk", "bash", "cabal", "ccl", "chezscheme", "clisp", "clojure",
	"csc", "csh", "csi", "dash", "dart", "dotnet", "elixir", "emacs",
	"erb", "erl", "escript", "gforth", "ghc", "gdb", "gnuplot",
	"groovy", "guile", "ipython", "irb", "janet", "java", "jshell",
	"jrunscript", "julia", "kotlin", "ksh",
	"lua", "lisp", "lldb", "mono", "mysql", "newlisp", "node", "npm",
	"npx", "nvim", "ocaml", "octave", "perl", "php", "pnpm", "psql",
	"python", "pypy", "pwsh", "racket", "runghc", "runhaskell", "ruby",
	"scala", "scheme", "sqlite", "stack", "swift", "tclsh", "tsx",
	"ts-node", "vim", "wish", "yarn", "zsh",
}

// isDetachedOrInterpreterCommand reports whether a base command name is a
// detached form, a scheduler or launcher family, or an interpreter. Wrapper
// commands are deliberately excluded: executing one is allowed, naming a
// detached program in its execution positions is not.
func isDetachedOrInterpreterCommand(name string) bool {
	if detachedLauncher(name) || childRestrictedCommands[name] {
		return true
	}
	for _, prefix := range interpreterNamePrefixes {
		if strings.HasPrefix(name, prefix) {
			return true
		}
	}
	return false
}

// findExecWordsAreSynchronous checks the words find uses to execute another
// program. The execution flag is matched on its runtime text so quoted or
// escaped spellings cannot hide it, and the whole command span after the
// flag — the executed program and its arguments, up to the ; or + terminator
// — must be plain literals none of which names a detached, scheduler, or
// wrapper program, so wrapper chains cannot reach a detached program through
// the executed command's arguments.
func findExecWordsAreSynchronous(args []*syntax.Word) bool {
	span := false
	for _, arg := range args[1:] {
		text := strings.ToLower(runtimeStaticText(arg))
		if !span {
			switch text {
			case "-exec", "-execdir", "-ok", "-okdir":
				span = true
			case "":
				// A word whose runtime text is unknowable could expand to
				// an execution flag, which would hide the executed program
				// from every check below, so it fails closed.
				return false
			default:
				// An unquoted word carrying brace or glob metacharacters
				// expands into different or multiple runtime words, so its
				// static text proves nothing about what find will receive.
				if wordBraceOrGlobProne(arg) {
					return false
				}
			}
			continue
		}
		if text == ";" || text == "+" {
			// A terminator ends this executed span; find allows further
			// execution flags after it, so scanning continues.
			span = false
			continue
		}
		if text == "{}" {
			continue
		}
		if !isPlainCommandName(text) {
			return false
		}
		base := baseCommandName(text)
		if isDetachedOrInterpreterCommand(base) || wrapperCommands[base] {
			return false
		}
	}
	return true
}

// synchronousCommandName reports whether a command word names a synchronous
// program. The word must be a single unquoted literal whose characters are
// all plain command-name characters: quoted, escaped, brace, and glob forms
// expand to a runtime name different from their literal text, so they cannot
// be proven synchronous and are rejected. Absolute and relative paths resolve
// to their base name before the detached-command lookup, and a word that
// names no executable at all (a trailing slash) is rejected outright.
func synchronousCommandName(word *syntax.Word) bool {
	name := strings.ToLower(literalWord(word))
	if !isPlainCommandName(name) {
		return false
	}
	base := baseCommandName(name)
	if base == "" {
		return false
	}
	return !isDetachedOrInterpreterCommand(base)
}

// synchronousProgramWord reports whether an argument word could name a
// program a wrapper executes. Path operands that name no executable
// (".", "..", or a trailing slash) cannot smuggle a program and pass; a word
// that is not a plain literal could name anything and fails closed; a plain
// literal fails only when its base name is a detached or scheduler program.
func synchronousProgramWord(word *syntax.Word) bool {
	return programWordText(strings.ToLower(literalWord(word)))
}

/* programWordText classifies one runtime program word: a word that is not a
 * plain literal could name any program and fails closed, path operands that
 * name no executable pass, and everything else must not name a detached or
 * interpreter program. */
func programWordText(name string) bool {
	if !isPlainCommandName(name) {
		return false
	}
	base := baseCommandName(name)
	if base == "" || base == "." || base == ".." {
		return true
	}
	return !isDetachedOrInterpreterCommand(base)
}

// isPlainCommandName reports whether the name consists only of characters
// bash treats literally in a command word, so the runtime command name
// cannot differ from the literal text.
func isPlainCommandName(name string) bool {
	if name == "" {
		return false
	}
	for _, r := range name {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
		case r == '.' || r == '_' || r == '-' || r == '/' || r == '+':
		default:
			return false
		}
	}
	return true
}

func baseCommandName(name string) string {
	if index := strings.LastIndex(name, "/"); index >= 0 {
		return name[index+1:]
	}
	return name
}

/*
childRestrictedCommands supplements detachedLauncher for the narrower child
profile. These include interpreters, remote clients, and build tools whose
payloads the child supervisor cannot prove synchronous.
*/
var childRestrictedCommands = map[string]bool{
	".": true, "ash": true,
	"atq": true, "atrm": true, "autossh": true, "bash": true,
	"bbsh": true, "bmake": true, "brew": true,
	"builtin": true, "bun": true, "command": true,
	"coproc": true, "csh": true, "dash": true,
	"deno": true, "docker": true,
	"elvish": true, "env": true, "es": true, "eval": true,
	"dc": true, "exec": true, "ex": true,
	"expect": true, "fish": true, "gawk": true,
	"ghci": true, "gio": true, "gmake": true,
	"jjs": true, "jruby": true,
	"kill": true, "killall": true, "ksh": true, "kubectl": true,
	"lftp": true, "lksh": true, "make": true,
	"mapfile": true, "mawk": true, "mksh": true, "mosh": true,
	"nc": true, "ncat": true, "netcat": true,
	"nawk": true, "nodejs": true, "nu": true,
	"pdksh": true, "parallel": true, "pkill": true, "prlimit": true,
	"octave": true, "oksh": true, "osascript": true,
	"osh": true, "podman": true, "posh": true, "powershell": true,
	"psql": true, "pwsh": true, "pythonw": true, "r": true, "rc": true,
	"readarray": true, "rbash": true, "rksh": true, "rsh": true, "rsync": true, "rscript": true,
	"rvim": true, "rview": true, "sash": true, "sbcl": true, "scp": true,
	"sed": true, "sftp": true,
	"sh": true, "sh.exe": true, "shopt": true, "source": true,
	"ssh": true, "systemctl": true,
	"tcsh": true, "trap": true,
	"vi": true, "view": true, "wish": true,
	"xargs": true, "xonsh": true,
	"genv": true, "gxargs": true,
	"yash": true, "zsh": true,
}

func readOnlyCall(call *syntax.CallExpr, workspace, cwd string) bool {
	if len(call.Assigns) > 0 || len(call.Args) == 0 {
		return false
	}
	name := literalWord(call.Args[0])
	if name == "" || !readOnlyCommands[name] {
		return false
	}
	args := make([]string, 0, len(call.Args)-1)
	for _, arg := range call.Args[1:] {
		/* Escaped literals carry their runtime text after backslash
		 * resolution, so the unescaped form is what the read-only tables and
		 * flag checks must classify. */
		text := unescapeShellText(literalWord(arg))
		if text == "" {
			return false
		}
		args = append(args, text)
		if strings.HasPrefix(text, "-") {
			if !flagAllowed(name, text) {
				return false
			}
			continue
		}
		if strings.ContainsAny(text, "*?[{") || strings.HasPrefix(text, "~") {
			return false
		}
		if pathOperandRequiresContainment(name, args, text) {
			scope, ok := PathScope(workspace, cwd, text)
			if !ok || scope != ScopeWorkspace {
				return false
			}
		}
	}
	return commandArgsAllowed(name, args)
}

var readOnlyCommands = map[string]bool{
	"cat": true, "find": true, "git": true, "grep": true,
	"head": true, "ls": true, "pwd": true, "rg": true,
	"tail": true, "test": true, "wc": true,
}

func flagAllowed(command, flag string) bool {
	if flag == "--" {
		return true
	}
	switch command {
	case "git":
		return gitFlagAllowed(flag)
	case "rg":
		return ripgrepFlagAllowed(flag)
	case "find":
		return !findDangerousArg(flag)
	default:
		return !strings.Contains(flag, "f") || command == "ls"
	}
}

func ripgrepFlagAllowed(flag string) bool {
	switch {
	case flag == "--pre", strings.HasPrefix(flag, "--pre="):
		return false
	case flag == "--pre-glob", strings.HasPrefix(flag, "--pre-glob="):
		return false
	case flag == "--hostname-bin", strings.HasPrefix(flag, "--hostname-bin="):
		return false
	case flag == "--search-zip", strings.HasPrefix(flag, "--search-zip="):
		return false
	case strings.HasPrefix(flag, "-") && !strings.HasPrefix(flag, "--"):
		return !strings.Contains(strings.TrimPrefix(flag, "-"), "z")
	default:
		return true
	}
}

func commandArgsAllowed(command string, args []string) bool {
	switch command {
	case "git":
		return gitArgsAllowed(args)
	case "find":
		for _, arg := range args {
			if findDangerousArg(arg) {
				return false
			}
		}
	}
	return true
}

func gitArgsAllowed(args []string) bool {
	subcommand := ""
	for _, arg := range args {
		if arg == "--" {
			break
		}
		if strings.HasPrefix(arg, "-") {
			continue
		}
		subcommand = arg
		break
	}
	switch subcommand {
	case "status", "diff", "log", "show", "rev-parse", "ls-files", "grep":
		return true
	default:
		return false
	}
}

func gitFlagAllowed(flag string) bool {
	if strings.Contains(flag, "=") {
		return false
	}
	switch flag {
	case "--", "--short", "--porcelain", "--branch", "--stat", "--name-only", "--name-status",
		"--cached", "--staged", "--color", "--no-color", "--oneline", "--decorate",
		"--all", "--remotes", "--tags", "--show-current", "--abbrev-ref", "--verify",
		"-s", "-b", "-p", "-u", "-U", "-M", "-C", "-n", "-1", "-2", "-3", "-4", "-5":
		return true
	default:
		return false
	}
}

func findDangerousArg(arg string) bool {
	switch arg {
	case "-L", "-H", "-delete", "-exec", "-execdir", "-ok", "-okdir", "-fprint", "-fprint0", "-fprintf", "-fls":
		return true
	default:
		return false
	}
}

func literalWord(word *syntax.Word) string {
	var b strings.Builder
	for _, part := range word.Parts {
		lit, ok := part.(*syntax.Lit)
		if !ok {
			return ""
		}
		b.WriteString(lit.Value)
	}
	return b.String()
}

// runtimeStaticText returns the text a word contributes at runtime when all
// of its parts are literal or quoted-literal, with quotes removed and
// backslash escapes resolved to the escaped character. It returns "" when
// any part is a dynamic expansion whose value is unknowable at review time.
func runtimeStaticText(word *syntax.Word) string {
	text, known := staticShellWord(word, false)
	if !known {
		return ""
	}
	return text
}

// Within double quotes Bash only removes backslashes before these characters.
var doubleQuoteEscapes = strings.NewReplacer("\\$", "$", "\\\x60", "\x60", "\\\"", "\"", "\\\\", "\\", "\\\n", "")

/*
staticShellWord always removes the current shell's quoting. For an unknown
expansion only the literal prefix is returned so callers can reject dynamic
option values. Nested scripts also require a single predictable word.
*/
func staticShellWord(word *syntax.Word, nested bool) (string, bool) {
	if nested && wordBraceOrGlobProne(word) {
		return "", false
	}
	var b strings.Builder
	for _, part := range word.Parts {
		switch p := part.(type) {
		case *syntax.Lit:
			b.WriteString(unescapeShellText(p.Value))
		case *syntax.SglQuoted:
			if p.Dollar && strings.Contains(p.Value, "\\") {
				// ANSI-C quoting decodes backslash escapes at runtime, so
				// the literal text with escapes is not the runtime text; a
				// form like $'\x2dexec' would hide a decoded flag. Escape
				// content is unknowable here and fails closed.
				return b.String(), false
			}
			b.WriteString(p.Value)
		case *syntax.DblQuoted:
			if p.Dollar {
				return b.String(), false
			}
			for _, inner := range p.Parts {
				lit, ok := inner.(*syntax.Lit)
				if !ok {
					return b.String(), false
				}
				b.WriteString(doubleQuoteEscapes.Replace(lit.Value))
			}
		default:
			return b.String(), false
		}
	}
	return b.String(), true
}

// wordBraceOrGlobProne reports whether an unquoted part of the word carries
// brace or glob metacharacters, so bash expands it into different or
// multiple runtime words regardless of its literal text. Quoted and dynamic
// parts are classified by their own rules.
func wordBraceOrGlobProne(word *syntax.Word) bool {
	for _, part := range word.Parts {
		lit, ok := part.(*syntax.Lit)
		if !ok {
			continue
		}
		if strings.ContainsAny(lit.Value, "{*?[") {
			return true
		}
	}
	return false
}

// unescapeShellText resolves backslash escapes the way bash resolves them in
func unescapeShellText(text string) string {
	if !strings.Contains(text, "\\") {
		return text
	}
	var b strings.Builder
	for index := 0; index < len(text); index++ {
		if text[index] == '\\' && index+1 < len(text) {
			b.WriteByte(text[index+1])
			index++
			continue
		}
		b.WriteByte(text[index])
	}
	return b.String()
}

func pathOperandRequiresContainment(command string, args []string, arg string) bool {
	if strings.Contains(arg, "/") || strings.HasPrefix(arg, ".") {
		return true
	}
	switch command {
	case "cat", "head", "tail", "wc", "ls", "find", "test":
		return true
	case "grep", "rg":
		count := 0
		for _, value := range args {
			if !strings.HasPrefix(value, "-") {
				count++
			}
		}
		return count > 1
	default:
		return false
	}
}
