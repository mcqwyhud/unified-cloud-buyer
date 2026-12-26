//go:build !windows

package providerconfig

import "os"

func replaceCredentialFile(source, destination string) error {
	return os.Rename(source, destination)
}
