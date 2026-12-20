// SPDX-License-Identifier: MIT
package native

import (
	"fmt"
	"os"
	"sync"
)

// The loader may reuse an existing image by its original pathname. Retaining
// that pathname's descriptor until the last owner unloads prevents descriptor
// recycling from associating a different verified file with the cached image.
// This registry owns only immutable code and descriptors, never wallet state.
var images = struct {
	sync.Mutex
	byDigest map[string]*codeImage
}{byDigest: make(map[string]*codeImage)}

type codeImage struct {
	backend engine
	info    Info
	file    *os.File
	refs    int
}

type imageLease struct {
	image  *codeImage
	digest string
	once   sync.Once
	err    error
}

// retained means ownership of file moved into the registry. For a matching
// image, the caller instead closes its redundant verification descriptor.
func acquireImage(digest string, file *os.File) (engine, Info, bool, error) {
	images.Lock()
	defer images.Unlock()
	if image := images.byDigest[digest]; image != nil {
		image.refs++
		return &imageLease{image: image, digest: digest}, image.info, false, nil
	}
	backend, info, err := loadEngine(fmt.Sprintf("/proc/self/fd/%d", file.Fd()))
	if err != nil {
		return nil, Info{}, false, err
	}
	image := &codeImage{backend: backend, info: info, file: file, refs: 1}
	images.byDigest[digest] = image
	return &imageLease{image: image, digest: digest}, info, true, nil
}

func (l *imageLease) execute(call invocation) (nativeResult, error) {
	return l.image.backend.execute(call)
}
func (l *imageLease) destroy(k kind, id uintptr) { l.image.backend.destroy(k, id) }
func (l *imageLease) close() error {
	l.once.Do(func() {
		images.Lock()
		defer images.Unlock()
		l.image.refs--
		if l.image.refs == 0 {
			// Library.Close has already drained calls and destroyed every child.
			// Serialize unload and descriptor release with all new acquisitions.
			l.err = l.image.backend.close()
			if err := l.image.file.Close(); l.err == nil {
				l.err = err
			}
			delete(images.byDigest, l.digest)
		}
	})
	return l.err
}
