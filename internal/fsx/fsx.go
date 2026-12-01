// Package fsx holds two small things every part that touches files uses the
// same way (spec 14.30.4, 14.30.6): a file is written whole or not at all,
// and an error of the operating system is told in the words of the tool.
package fsx

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
)

// WriteAtomic writes data to path through a temporary file next to it, so
// that a crash in the middle leaves the old file as it was. The folder of
// path must exist.
func WriteAtomic(path string, data []byte, perm os.FileMode) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".*.tmp")
	if err != nil {
		return err
	}
	name := tmp.Name()
	_, err = tmp.Write(data)
	if err == nil {
		err = tmp.Sync()
	}
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Chmod(name, perm)
	}
	if err == nil {
		err = os.Rename(name, path)
	}
	if err != nil {
		os.Remove(name)
	}
	return err
}

// The kinds of trouble Why tells apart.
const (
	Busy    = "Excel などのプログラムで開いています。閉じてから、もう一度押してください"
	Denied  = "書けない場所か、読み取り専用のファイルです"
	Missing = "ありません"
	Full    = "ディスクがいっぱいです"
	TooLong = "フォルダとファイルの名前が長すぎます"
)

// Why tells why the operating system refused, in one phrase without a full
// stop. An error it does not know is given as it is (the text of the error).
// A nil error gives "".
func Why(err error) string {
	if err == nil {
		return ""
	}
	if kind := kindOf(err); kind != "" {
		return kind
	}
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return Missing
	case errors.Is(err, fs.ErrPermission):
		return Denied
	}
	var pe *fs.PathError
	if errors.As(err, &pe) {
		return pe.Err.Error()
	}
	var le *os.LinkError
	if errors.As(err, &le) {
		return le.Err.Error()
	}
	return err.Error()
}

// InUse tells whether err says that another program holds the file.
func InUse(err error) bool { return kindOf(err) == Busy }

func kindOf(err error) string {
	var errno syscall.Errno
	if !errors.As(err, &errno) {
		return ""
	}
	return kindOfErrno(errno)
}
