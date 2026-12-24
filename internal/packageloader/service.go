package packageloader

import (
	"context"
	"errors"
	"fmt"
	"os"
	"slices"
	"sync"

	"github.com/Zts0hg/vulpine/internal/extensionproc"
	"github.com/Zts0hg/vulpine/internal/packageconfig"
)

/* Service retains the selected generation until its process has been reaped. */
type Service struct {
	*extensionproc.Service
	/* EnvNames identifies the channel variables removed from the host environment. */
	EnvNames []string
	snapshot *packageconfig.Snapshot
	once     sync.Once
	closeErr error
}

/* StartService transfers declared credentials to the selected child before any other subprocess starts. */
func StartService(ctx context.Context, stores *packageconfig.Stores, name string) (*Service, error) {
	return StartServiceWithPreflight(ctx, stores, name, nil)
}

/* StartServiceWithPreflight checks local settings after credential separation and before process launch. */
func StartServiceWithPreflight(ctx context.Context, stores *packageconfig.Stores, name string, check func() error) (result *Service, err error) {
	if stores == nil || name == "" {
		return nil, fmt.Errorf("package stores and a service name are required")
	}
	snapshot, err := stores.StartupSnapshot(ctx)
	if err != nil {
		return nil, err
	}
	defer func() {
		if result == nil {
			err = errors.Join(err, snapshot.Close())
		}
	}()
	var selected *packageconfig.Selection
	for i := range snapshot.Selections {
		selection := &snapshot.Selections[i]
		if selection.Record.Name == name {
			selected = selection
			continue
		}
		if err := snapshot.Release(selection.Record.Name); err != nil {
			return nil, err
		}
	}
	if selected == nil {
		for _, failure := range snapshot.StoreErrors {
			if failure != nil {
				return nil, failure
			}
		}
		return nil, fmt.Errorf("service package %q is not installed", name)
	}
	var item loadedPackage
	if err := prepare(ctx, &item, *selected, Config{}); err != nil {
		return nil, fmt.Errorf("validate service package %q: %w", name, err)
	}
	service := item.manifest.Service
	if service == nil {
		return nil, fmt.Errorf("package %q has no service declaration", name)
	}
	env := make([]string, 0, len(service.Env)+7)
	for _, key := range []string{"HOME", "PATH", "TMPDIR", "TEMP", "TMP", "SYSTEMROOT", "USERPROFILE"} {
		if value, ok := os.LookupEnv(key); ok {
			env = append(env, key+"="+value)
		}
	}
	for _, key := range service.Env {
		if value, ok := os.LookupEnv(key); ok {
			env = append(env, key+"="+value)
			if err := os.Unsetenv(key); err != nil {
				return nil, fmt.Errorf("remove service credential %s: %w", key, err)
			}
		}
	}
	if check != nil {
		if err := check(); err != nil {
			return nil, err
		}
	}
	process, err := extensionproc.StartService(ctx, selected.Root, service.Command, env)
	if err != nil {
		return nil, err
	}
	return &Service{Service: process, EnvNames: slices.Clone(service.Env), snapshot: snapshot}, nil
}

/* Close discharges the child before releasing its lease. Retain the lease on uncertain cleanup. */
func (s *Service) Close() error {
	s.once.Do(func() {
		s.closeErr = s.Service.Close()
		if s.closeErr == nil {
			s.closeErr = s.snapshot.Close()
		}
	})
	return s.closeErr
}
