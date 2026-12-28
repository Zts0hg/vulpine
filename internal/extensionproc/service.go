package extensionproc

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"sync"
	"time"

	"github.com/Zts0hg/vulpine/internal/processtree"
)

/* Service owns one foreground process and its pipes. Always call Close, even after Wait. */
type Service struct {
	/* Stdin carries host messages to the service. */
	Stdin io.WriteCloser
	/* Stdout carries service messages to the host. */
	Stdout    io.ReadCloser
	tree      processtree.Tree
	done      chan struct{}
	waitErr   error
	closeOnce sync.Once
	closeErr  error
}

/* StartService forwards only the explicit environment and discards raw stderr. */
func StartService(ctx context.Context, root *os.Root, command, env []string) (*Service, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if len(command) == 0 || env == nil {
		return nil, fmt.Errorf("service command and explicit environment required")
	}
	if !filepath.IsLocal(command[0]) {
		return nil, fmt.Errorf("service executable must be package-relative")
	}
	args := slices.Clone(command)
	args[0] = "./" + path.Clean(args[0])
	binary, err := resolveCommand(Config{Root: root, Command: args})
	if err != nil {
		return nil, err
	}
	cmd := exec.Command(binary, args[1:]...)
	cmd.Dir = root.Name()
	cmd.Env = env
	input, stdin, err := os.Pipe()
	if err != nil {
		return nil, err
	}
	defer input.Close()
	stdout, output, err := os.Pipe()
	if err != nil {
		stdin.Close()
		return nil, err
	}
	defer output.Close()
	cmd.Stdin, cmd.Stdout = input, output
	tree, err := processtree.Start(cmd)
	if err != nil {
		stdin.Close()
		stdout.Close()
		return nil, err
	}
	child := &Service{Stdin: stdin, Stdout: stdout, tree: tree, done: make(chan struct{})}
	go func() { child.waitErr = cmd.Wait(); close(child.done) }()
	return child, nil
}

/* Wait observes the one process outcome. Cancelling the wait does not stop the child. */
func (s *Service) Wait(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-s.done:
		return s.waitErr
	}
}

/* Close shuts the protocol pipes and reaps the tree under a fresh deadline. */
func (s *Service) Close() error {
	s.closeOnce.Do(func() {
		deadline := time.Now().Add(CleanupTimeout)
		s.Stdin.Close()
		s.Stdout.Close()
		signalErr := s.tree.Signal(false)
		select {
		case <-s.done:
		case <-time.After(100 * time.Millisecond):
		}
		treeErr := s.tree.Close(time.Until(deadline))
		var waitErr error
		select {
		case <-s.done:
		case <-time.After(max(time.Until(deadline), time.Nanosecond)):
			waitErr = fmt.Errorf("service process was not reaped within %s", CleanupTimeout)
		}
		if cause := errors.Join(signalErr, treeErr, waitErr); cause != nil {
			s.closeErr = &CleanupError{Cause: cause}
		}
	})
	return s.closeErr
}
