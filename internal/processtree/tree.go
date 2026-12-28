// Package processtree starts commands inside platform process-tree boundaries.
package processtree

import (
	"fmt"
	"os"
	"os/exec"
	"sync"
	"time"
)

const treeExitPollInterval = 10 * time.Millisecond

// Tree owns the complete process tree rooted at one started command.
type Tree interface {
	Signal(force bool) error
	/* Release stops owning the tree without terminating it: the direct
	 * command has finished on its own, so detached survivors are allowed to
	 * keep running. */
	Release(timeout time.Duration) error
	Close(timeout time.Duration) error
}

/*
	A foreground service owns this process until all its workers have

stopped. Unix anchors share the open lock description across a crash.
Windows jobs already terminate on last handle close.
*/
var foreground struct {
	sync.RWMutex
	lock *os.File
}

// BindOwner retains the foreground owner's lock for every subsequently
// started tree. Unbind after joining workers, before closing the lock.
func BindOwner(lock *os.File) (func(), error) {
	foreground.Lock()
	defer foreground.Unlock()
	if lock == nil || foreground.lock != nil {
		return nil, fmt.Errorf("process tree owner unavailable")
	}
	foreground.lock = lock
	return sync.OnceFunc(func() {
		foreground.Lock()
		defer foreground.Unlock()
		foreground.lock = nil
	}), nil
}

// Start starts cmd only after installing the platform process-tree boundary.
func Start(cmd *exec.Cmd) (Tree, error) {
	return start(cmd)
}

func waitForTreeExit(timeout time.Duration, exited func() (bool, error)) error {
	if timeout <= 0 {
		timeout = time.Millisecond
	}
	deadline := time.Now().Add(timeout)
	for {
		done, err := exited()
		if err != nil {
			return err
		}
		if done {
			return nil
		}
		remaining := time.Until(deadline)
		if remaining <= 0 {
			return fmt.Errorf("process tree was not reaped within %s", timeout)
		}
		delay := treeExitPollInterval
		if remaining < delay {
			delay = remaining
		}
		time.Sleep(delay)
	}
}
