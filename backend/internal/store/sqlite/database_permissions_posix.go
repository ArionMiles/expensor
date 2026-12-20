//go:build !windows

package sqlite

import "os"

func hasPrivateDatabaseMode(info os.FileInfo, required os.FileMode) bool {
	mode := info.Mode().Perm()
	return mode&required == required && mode&0o077 == 0
}

func validateDatabaseACL(*os.File, string) error {
	return nil
}
