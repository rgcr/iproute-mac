package net

import (
	"errors"
	"fmt"
	"syscall"
)

var (
	// ErrNotSupported indicates the operation is not supported on macOS.
	ErrNotSupported = errors.New("not supported on macOS")

	// ErrNotImplemented indicates the feature is planned but not yet built.
	ErrNotImplemented = errors.New("not yet implemented")

	// ErrPermission indicates the operation requires elevated privileges.
	ErrPermission = errors.New("operation requires root privileges")

	// ErrNotFound indicates the requested object does not exist.
	ErrNotFound = errors.New("not found")

	// ErrExists indicates the object already exists.
	ErrExists = errors.New("already exists")

	// ErrInvalidArg indicates an invalid argument was provided.
	ErrInvalidArg = errors.New("invalid argument")
)

// wrapSyscallErr translates common errno values into sentinel errors.
// It preserves the original error in the chain via %w so callers can
// still inspect the underlying syscall.Errno if needed.
func wrapSyscallErr(context string, err error) error {
	if err == nil {
		return nil
	}

	var errno syscall.Errno
	if !errors.As(err, &errno) {
		return fmt.Errorf("%s: %w", context, err)
	}

	switch errno {
	case syscall.EPERM, syscall.EACCES:
		return fmt.Errorf("%s: %w", context, ErrPermission)
	case syscall.ENOENT, syscall.ENXIO, syscall.ESRCH:
		return fmt.Errorf("%s: %w", context, ErrNotFound)
	case syscall.EEXIST:
		return fmt.Errorf("%s: %w", context, ErrExists)
	case syscall.EINVAL:
		return fmt.Errorf("%s: %w", context, ErrInvalidArg)
	default:
		return fmt.Errorf("%s: %w", context, err)
	}
}
