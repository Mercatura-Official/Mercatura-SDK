// SPDX-License-Identifier: MIT
package native

import (
	"context"
	"errors"
	"os"
	"sync"
	"testing"
)

func TestVerifiedImageIsSealedAgainstMutation(t *testing.T) {
	if !Available() {
		t.Skip("sealed native image requires the Linux cgo build")
	}
	file, err := createImageFile()
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	data := []byte("owned immutable image fixture")
	if _, err = file.Write(data); err != nil {
		t.Fatal(err)
	}
	if err = sealImageFile(file); err != nil {
		t.Fatal(err)
	}
	if _, err = file.WriteAt([]byte("changed"), 0); err == nil {
		t.Fatal("verified native bytes remain writable")
	}
	if err = file.Truncate(0); err == nil {
		t.Fatal("verified native bytes can shrink")
	}
	if err = file.Truncate(int64(len(data) + 1)); err == nil {
		t.Fatal("verified native bytes can grow")
	}
	read := make([]byte, len(data))
	if _, err = file.ReadAt(read, 0); err != nil || string(read) != string(data) {
		t.Fatal("sealed bytes changed", err)
	}
}

func TestSharedImageLastOwnerControlsUnload(t *testing.T) {
	l := testLibrary(t)
	lease, ok := l.state.backend.(*imageLease)
	if !ok {
		t.Fatal("native image has no lifetime lease")
	}
	file := lease.image.file
	var workers sync.WaitGroup
	failures := make(chan error, 32)
	for range 16 {
		workers.Go(func() {
			second, err := Open(context.Background(), Config{Path: l.state.config.Path})
			if err != nil {
				failures <- err
				return
			}
			if _, err = second.RandomBytes(context.Background(), 16); err != nil {
				failures <- err
			}
			if err = second.Close(); err != nil {
				failures <- err
			}
		})
	}
	workers.Wait()
	close(failures)
	for err := range failures {
		t.Error(err)
	}
	if _, err := file.Stat(); err != nil {
		t.Fatal("another owner released original descriptor", err)
	}
	if err := l.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := file.Stat(); !errors.Is(err, os.ErrClosed) {
		t.Fatal("last owner did not release its descriptor")
	}
	images.Lock()
	remaining := len(images.byDigest)
	images.Unlock()
	if remaining != 0 {
		t.Fatal("closed native images retained", remaining)
	}
}
