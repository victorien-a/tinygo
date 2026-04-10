//go:build gamecube

// This file implements target-specific things for the Nintendo GameCube
// (Gekko CPU, PPC 750CXe @ 486 MHz). It targets bare-metal with no OS,
// no C runtime, and no libogc.

package runtime

import "unsafe"

// putchar discards the character for now. Phase 0 has no serial output.
// USB Gecko output will be wired in a later phase.
func putchar(c byte) {
	// TODO: USB Gecko serial (EXI channel 1 device)
}

func getchar() byte {
	// TODO: USB Gecko serial
	return 0
}

func buffered() int {
	// TODO: USB Gecko serial
	return 0
}

// ticksToNanoseconds converts Gekko Time Base Register (TBR) ticks to
// nanoseconds.
//
// The TBR increments at bus clock / 4. Bus clock = 162 MHz, so
// TBR frequency = 40.5 MHz.
//
//	ns = ticks * 1e9 / 40_500_000
//	   = ticks * 2000 / 81       (both sides divided by 500_000)
func ticksToNanoseconds(ticks timeUnit) int64 {
	return int64(ticks) * 2000 / 81
}

// nanosecondsToTicks converts nanoseconds to Gekko TBR ticks.
//
//	ticks = ns * 40_500_000 / 1e9
//	      = ns * 81 / 2000
func nanosecondsToTicks(ns int64) timeUnit {
	return timeUnit(ns * 81 / 2000)
}

// ticks returns the current TBR value. For Phase 0 this returns 0 because
// reading the TBR requires a mftb assembly instruction which will be
// added in pkg/gekko/tbr.s in a later phase.
func ticks() timeUnit {
	// TODO: replace with mftb read from pkg/gekko/tbr.s
	return 0
}

// sleepTicks spins for approximately d TBR ticks.
// Phase 0: pure software spin loop (no TBR access yet).
//
//go:noinline
func sleepTicks(d timeUnit) {
	// Rough approximation: burn CPU cycles proportional to d.
	// Each iteration is ~several cycles; this is not accurate.
	// Will be replaced with a proper TBR-based loop in a later phase.
	for i := timeUnit(0); i < d; i++ {
		// Prevent the compiler from optimising away the loop.
		_ = i
	}
}

func exit(code int) {
	abort()
}

// abort halts the CPU in an infinite loop. On a real GameCube this is the
// only safe thing to do when the runtime has no OS to return to.
func abort() {
	for {
	}
}

// Linker-provided symbols used to initialise .bss and .data at startup.

//go:extern _sbss
var _sbss [0]byte

//go:extern _ebss
var _ebss [0]byte

//go:extern _sdata
var _sdata [0]byte

//go:extern _edata
var _edata [0]byte

//go:extern _sidata
var _sidata [0]byte

// preinit zeroes .bss and copies initialised .data from its load address.
// The DOL loader places everything correctly in MEM1, but .data's initial
// values are stored at _sidata (immediately after .text/.rodata) and must
// be copied to _sdata at run time.
func preinit() {
	// Zero .bss
	ptr := unsafe.Pointer(&_sbss)
	for ptr != unsafe.Pointer(&_ebss) {
		*(*uint32)(ptr) = 0
		ptr = unsafe.Add(ptr, 4)
	}

	// Copy .data initial values from load address to RAM address.
	src := unsafe.Pointer(&_sidata)
	dst := unsafe.Pointer(&_sdata)
	for dst != unsafe.Pointer(&_edata) {
		*(*uint32)(dst) = *(*uint32)(src)
		dst = unsafe.Add(dst, 4)
		src = unsafe.Add(src, 4)
	}
}

// main is the C-level entry point called by the DOL entry stub (_start).
// It initialises the Go runtime and then runs the user program.
//
//export main
func main() {
	preinit()
	run()
}
