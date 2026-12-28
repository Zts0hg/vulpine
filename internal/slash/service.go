package slash

import (
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/Zts0hg/vulpine/internal/privatefile"
)

/*
NewServiceRegistry loads project commands and skills from the authorized
configuration root while keeping execution in work. Personal grants are
canonical skill names, including colon-separated subdirectories. Resolve
those exact names without traversing unrelated user directories.
*/
func NewServiceRegistry(work, project, home string, granted []string) *Registry {
	r := NewRegistry(work).WithoutDiscovery()
	personal, err := os.OpenRoot(home)
	if err != nil {
		return r
	}
	defer personal.Close()
	registerServiceGrants(r, personal, home, granted)
	repo, err := os.OpenRoot(project)
	if err != nil {
		return r
	}
	defer repo.Close()
	userInfo, userErr := personal.Stat(".")
	projectInfo, projectErr := repo.Stat(".")
	if userErr != nil || projectErr != nil || os.SameFile(userInfo, projectInfo) {
		return r
	}
	for _, cmd := range serviceProjectCommands(repo, project) {
		r.Register(cmd)
	}
	return r
}

/* registerServiceGrants looks up only explicitly allowed canonical names. */
func registerServiceGrants(r *Registry, personal *os.Root, home string, granted []string) {
	for _, source := range []struct {
		dir  string
		kind CommandSource
	}{{claudeDir, SourceClaudeUser}, {vulpineDir, SourceVulpineUser}} {
		for _, name := range granted {
			rel := strings.ReplaceAll(name, ":", "/")
			if name == "." || strings.ContainsAny(name, "/\\") || !fs.ValidPath(rel) {
				continue
			}
			local, err := filepath.Localize(rel)
			if err != nil {
				continue
			}
			relative := filepath.Join(source.dir, skillsSubdir, local)
			root := serviceDirectory(personal, relative)
			if root == nil {
				continue
			}
			dir := filepath.Join(home, relative)
			cmd, ok := loadCommandFile(root, dir, skillFileName, name, source.kind)
			root.Close()
			if ok {
				cmd.SkillDir = dir
				r.Register(cmd)
			}
		}
	}
}

/* serviceProjectCommands confines both supported layouts to the authorized project. */
func serviceProjectCommands(repo *os.Root, project string) []*Command {
	var commands []*Command
	for _, source := range []struct {
		dir  string
		kind CommandSource
	}{{claudeDir, SourceClaudeProject}, {vulpineDir, SourceVulpineProject}} {
		for _, subdir := range []string{commandsSubdir, skillsSubdir} {
			relative := filepath.Join(source.dir, subdir)
			root := serviceDirectory(repo, relative)
			if root == nil {
				continue
			}
			dir := filepath.Join(project, relative)
			commands = append(commands, loadFromResourceDir(dir, source.kind, subdir == commandsSubdir, root)...)
			root.Close()
		}
	}
	return dedupCommands(commands)
}

/*
serviceDirectory opens a specific command or skill directory without
following links between scopes or from a granted name to a different skill.
*/
func serviceDirectory(base *os.Root, relative string) *os.Root {
	root := base
	for _, name := range strings.Split(relative, string(filepath.Separator)) {
		before, err := root.Lstat(name)
		if err != nil || !before.IsDir() {
			if root != base {
				root.Close()
			}
			return nil
		}
		next, err := root.OpenRoot(name)
		if root != base {
			root.Close()
		}
		if err != nil {
			return nil
		}
		opened, err := next.Stat(".")
		if err != nil || !os.SameFile(before, opened) {
			next.Close()
			return nil
		}
		root = next
	}
	return root
}

/*
readServiceCommand validates the opened file before reading. Reject hard
links because determining their other names would require enumerating
personal resources that the operator did not authorize.
*/
func readServiceCommand(root *os.Root, rel, path string) ([]byte, error) {
	local := filepath.FromSlash(rel)
	before, err := root.Lstat(local)
	if err != nil || !before.Mode().IsRegular() || privatefile.Protected(path) {
		return nil, fs.ErrPermission
	}
	file, err := root.OpenFile(local, serviceReadFlags, 0)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil || !info.Mode().IsRegular() || !os.SameFile(before, info) || !singleServiceLink(file, info) {
		return nil, fs.ErrPermission
	}
	data, err := io.ReadAll(io.LimitReader(file, maxCommandFileSize+1))
	if err != nil || len(data) > maxCommandFileSize {
		return nil, errors.New("command file exceeds limit or cannot be read")
	}
	if privatefile.ContainsStore(string(data)) {
		return nil, privatefile.ErrPrivate
	}
	return data, nil
}
