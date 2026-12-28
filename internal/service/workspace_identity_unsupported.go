//go:build !unix && !windows

package service

import "errors"

/* directoryIdentity declines service work on platforms without stable directory identity. */
func directoryIdentity(string) (string, error) {
	return "", errors.New("service directory identity unavailable")
}
