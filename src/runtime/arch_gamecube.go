//go:build gamecube

// Architecture constants and helpers for the Nintendo GameCube (PPC750 / Gekko).
// The target pretends to be "arm" (goarch) for TinyGo's 32-bit ABI, but the
// actual ISA is PowerPC, so we provide our own arch shim here.

package runtime

const GOARCH = "arm"

// The bitness of the CPU (32-bit PowerPC).
const TargetBits = 32

// deferExtraRegs is the number of extra registers saved in a defer frame.
// PPC has no Thumb/RISC-V quirks here; use the same value as ARM.
const deferExtraRegs = 0

// callInstSize is the size of a branch-and-link (bl) instruction on PPC (4 bytes).
const callInstSize = 4

// linux_* constants expected by the runtime (unused on baremetal, but the
// compiler may reference them when goos=linux is selected).
const (
	linux_MAP_ANONYMOUS = 0x20
	linux_SIGBUS        = 7
	linux_SIGILL        = 4
	linux_SIGSEGV       = 11
)

// align rounds ptr up to the nearest 8-byte boundary (double-word aligned),
// matching what the PPC ABI requires for the stack and heap.
func align(ptr uintptr) uintptr {
	return (ptr + 7) &^ 7
}

// getCurrentStackPointer returns the current stack pointer via LLVM's
// stacksave intrinsic (platform-independent).
func getCurrentStackPointer() uintptr {
	return uintptr(stacksave())
}

// procPin / procUnpin are called by sync/atomic to prevent goroutine migration.
// With scheduler=none there is only one goroutine, so these are no-ops.

//go:linkname procPin sync/atomic.runtime_procPin
func procPin() {}

//go:linkname procUnpin sync/atomic.runtime_procUnpin
func procUnpin() {}
