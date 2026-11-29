package security

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"syscall"
)

// Hold a read-only handle which denies writes and deletion until CreateProcess
// has returned. This reduces the verify/launch substitution window.
func LockVerified(path, want string, max int64) (*os.File, error) {
	if e := PlainPath(path); e != nil {
		return nil, e
	}
	p, e := syscall.UTF16PtrFromString(path)
	if e != nil {
		return nil, e
	}
	h, e := syscall.CreateFile(p, syscall.GENERIC_READ, syscall.FILE_SHARE_READ, nil, syscall.OPEN_EXISTING, 0x00200000, 0)
	if e != nil {
		return nil, e
	}
	f := os.NewFile(uintptr(h), path)
	ok := false
	defer func() {
		if !ok {
			f.Close()
		}
	}()
	var info syscall.ByHandleFileInformation
	if e = syscall.GetFileInformationByHandle(h, &info); e != nil || info.FileAttributes&syscall.FILE_ATTRIBUTE_REPARSE_POINT != 0 || info.NumberOfLinks != 1 {
		return nil, fmt.Errorf("unexpected executable file attributes")
	}
	st, e := f.Stat()
	if e != nil || !st.Mode().IsRegular() || st.Size() > max {
		return nil, fmt.Errorf("invalid executable file")
	}
	hash := sha256.New()
	n, e := io.Copy(hash, io.LimitReader(f, max+1))
	if e != nil || n > max || hex.EncodeToString(hash.Sum(nil)) != want {
		return nil, fmt.Errorf("add-on integrity verification failed")
	}
	if e = PlainPath(path); e != nil {
		return nil, e
	}
	ok = true
	return f, nil
}
