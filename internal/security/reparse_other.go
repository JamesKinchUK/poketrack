//go:build !windows

package security

func reparse(p string) bool { return false }
