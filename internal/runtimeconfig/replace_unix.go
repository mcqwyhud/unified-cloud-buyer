//go:build !windows

package runtimeconfig

import "os"

func replaceFile(source, destination string) error {
	return os.Rename(source, destination)
}
