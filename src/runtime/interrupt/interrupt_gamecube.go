//go:build gamecube

package interrupt

// State represents the previous global interrupt state.
// On the GameCube (PPC750), this would hold the Machine State Register (MSR)
// value before disabling interrupts (bit EE, external interrupt enable).
// Phase 0: implemented as no-ops until we wire mfmsr/mtmsr assembly.
type State uintptr

// Disable disables all interrupts and returns the previous interrupt state.
func Disable() (state State) {
	// TODO: PPC mfmsr / rlwinm (clear EE bit) / mtmsr sequence.
	return 0
}

// Restore restores interrupts to what they were before.
func Restore(state State) {
	// TODO: mtmsr state
}

// In returns whether the system is currently in an interrupt.
func In() bool {
	// TODO: check SRR1 or a runtime flag set by the exception vector.
	return false
}
