//go:build cgo && linux

// SPDX-License-Identifier: MIT
package native

/*
#cgo CFLAGS: -D_GNU_SOURCE
#cgo LDFLAGS: -ldl
#include "bridge.h"
#include <sys/mman.h>
#include <fcntl.h>
static int m_go_image_new(void) {
    return memfd_create("mercatura-verified-image", MFD_CLOEXEC | MFD_ALLOW_SEALING);
}
static int m_go_image_seal(int fd) {
    return fcntl(fd, F_ADD_SEALS, F_SEAL_SEAL | F_SEAL_SHRINK | F_SEAL_GROW | F_SEAL_WRITE);
}
*/
import "C"
import (
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/failure"
	"os"
	"runtime"
	"unsafe"
)

type cEngine struct{ library *C.m_go_library }

// Available reports whether this build includes the Linux cgo adapter. It does
// not imply that a native library is installed, trusted or loaded.
func Available() bool { return true }
func createImageFile() (*os.File, error) {
	fd := C.m_go_image_new()
	if fd < 0 {
		return nil, failure.New(sdk.NATIVE_LIBRARY_UNAVAILABLE)
	}
	return os.NewFile(uintptr(fd), "mercatura-verified-image"), nil
}
func sealImageFile(file *os.File) error {
	if C.m_go_image_seal(C.int(file.Fd())) != 0 {
		return failure.New(sdk.NATIVE_LIBRARY_UNAVAILABLE)
	}
	return nil
}
func loadEngine(path string) (engine, Info, error) {
	name := C.CString(path)
	defer C.free(unsafe.Pointer(name))
	var status C.uint32_t
	library := C.m_go_open(name, &status)
	if library == nil {
		return nil, Info{}, nativeError(uint32(status))
	}
	e := &cEngine{library}
	info := Info{ABIVersion: uint32(C.m_go_abi(library)), Version: C.GoString(C.m_go_version(library)), Capabilities: Capability(C.m_go_capabilities(library))}
	return e, info, nil
}
func (e *cEngine) execute(call invocation) (nativeResult, error) {
	request := C.m_go_request_new()
	if request == nil {
		return nativeResult{}, failure.New(sdk.MEMORY_ALLOCATION_FAILED)
	}
	defer C.m_go_request_free(request)
	for i, input := range call.inputs {
		if len(input) > 0 {
			p := C.m_go_copy(unsafe.Pointer(&input[0]), C.size_t(len(input)))
			runtime.KeepAlive(input)
			if p == nil {
				return nativeResult{}, failure.New(sdk.MEMORY_ALLOCATION_FAILED)
			}
			request.input[i] = (*C.uint8_t)(p)
			request.length[i] = C.size_t(len(input))
		}
	}
	for i, n := range call.numbers {
		request.number[i] = C.uint32_t(n)
	}
	for i, h := range call.handles {
		request.handles[i] = C.uintptr_t(h)
	}
	if call.output > 0 {
		request.output = (*C.uint8_t)(C.calloc(1, C.size_t(call.output)))
		if request.output == nil {
			return nativeResult{}, failure.New(sdk.MEMORY_ALLOCATION_FAILED)
		}
		request.capacity = C.size_t(call.output)
	}
	status := uint32(C.m_go_dispatch(e.library, C.int(call.op), request))
	result := nativeResult{code: status, written: int(request.written)}
	for i, k := range call.creates {
		result.created[i] = uintptr(C.m_go_created_id(request, C.int(i), C.int(k)))
	}
	for i := range result.numbers {
		result.numbers[i] = uint32(request.result_number[i])
	}
	for i := range result.metadata {
		result.metadata[i] = byte(request.metadata[i])
	}
	if status == 0 && call.output > 0 {
		if call.op == op_mca_get_domain {
			if result.written < 0 || result.written > call.output {
				return result, failure.New(sdk.NATIVE_ABI_MISMATCH)
			}
			result.data = C.GoBytes(unsafe.Pointer(request.output), C.int(result.written))
		} else {
			result.data = C.GoBytes(unsafe.Pointer(request.output), C.int(call.output))
		}
	}
	return result, nil
}
func (e *cEngine) destroy(k kind, id uintptr) {
	var request C.m_go_request
	request.handles[0] = C.uintptr_t(id)
	var op operation
	switch k {
	case seedKind:
		op = op_mca_master_seed_destroy
	case secretKind:
		op = op_mca_secret_key_destroy
	case publicKind:
		op = op_mca_public_key_destroy
	case walletKind:
		op = op_mca_wallet_key_destroy
	}
	C.m_go_dispatch(e.library, C.int(op), &request)
}
func (e *cEngine) close() error {
	if e.library != nil {
		C.m_go_close(e.library)
		e.library = nil
	}
	return nil
}
