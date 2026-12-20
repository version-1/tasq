// Package projectlock coordinates local project use and deletion across processes.
package projectlock

import (
	"fmt"
	"os"
	"path/filepath"
	"syscall"
)

type Directory string

func (d Directory) Use(id int64) (*os.File, error)       { return d.acquire(id, syscall.LOCK_SH) }
func (d Directory) TryDelete(id int64) (*os.File, error) { return d.acquire(id, syscall.LOCK_EX) }

// Keep the file after close so all contenders always lock the same inode.
func (d Directory) acquire(id int64, mode int) (*os.File, error) {
	path := filepath.Join(string(d), fmt.Sprintf("project-%d.lock", id))
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(f.Fd()), mode|syscall.LOCK_NB); err != nil {
		f.Close()
		return nil, err
	}
	return f, nil
}
