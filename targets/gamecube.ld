/* Linker script for Nintendo GameCube bare-metal (TinyGo / DOL image)
 *
 * Memory map (from CLAUDE.md / gamecube.ld spec):
 *
 *   0x80000000 – 0x800030FF   12 KB  System area / exception vectors — reserved
 *   0x80003100 –              start  .text, .rodata, .data, .bss  (entry _start)
 *              – 0x81500000          GC heap  (heapEnd = 0x81500000)
 *   0x81500000 – 0x81510000   64 KB  Audio DMA buffer (64-byte aligned)
 *   0x81510000 – 0x81550000  256 KB  GP FIFO ring buffer (32-byte aligned)
 *   0x81550000 – 0x815E6000  600 KB  XFB0 (640×480 YUV422)
 *   0x815E6000 – 0x8167C000  600 KB  XFB1
 *   0x8167C000 – 0x817BC000  256 KB  Stack (grows DOWN, R1 = 0x817BC000)
 *   0x817BC000 – 0x81800000  256 KB  Stack guard (unmapped — leave as gap)
 *
 * The DOL loader copies all sections directly into MEM1. There is no flash;
 * everything is in RAM. FLASH_TEXT is aliased to MEM1 so that the standard
 * AT>FLASH_TEXT pattern still works for .data initialisation.
 */

OUTPUT_ARCH(powerpc)
ENTRY(main)

MEMORY
{
    /* Usable MEM1: from just after the system area up to (but not including)
     * the stack guard. Stack occupies 0x8167C000–0x817BC000 (grows down).
     * We include the stack region in the memory map so the linker can place
     * the _stack_top symbol; the stack itself is not filled by sections. */
    MEM1 (rwx) : ORIGIN = 0x80003100, LENGTH = 0x817BC000 - 0x80003100
}

/* DOL is loaded directly into RAM — no separate flash region. */
REGION_ALIAS("FLASH_TEXT", MEM1)

SECTIONS
{
    /* ------------------------------------------------------------------ */
    /* Code and read-only data                                             */
    /* ------------------------------------------------------------------ */
    .text :
    {
        . = ALIGN(4);
        KEEP(*(.init))
        KEEP(*(.init.*))
        *(.text)
        *(.text.*)
        . = ALIGN(4);
        *(.rodata)
        *(.rodata.*)
        . = ALIGN(4);
    } >MEM1

    /* ------------------------------------------------------------------ */
    /* Initialised globals (.data) — stored here; copied to RAM at boot    */
    /* ------------------------------------------------------------------ */

    /* Record where the initialisers live (load address of .data). */
    _sidata = LOADADDR(.data);

    .data :
    {
        . = ALIGN(4);
        _sdata = .;
        *(.sdata)
        *(.sdata.*)
        *(.data)
        *(.data.*)
        . = ALIGN(4);
        _edata = .;
    } >MEM1 AT>FLASH_TEXT

    /* ------------------------------------------------------------------ */
    /* Zero-initialised globals (.bss)                                     */
    /* ------------------------------------------------------------------ */
    .bss (NOLOAD) :
    {
        . = ALIGN(4);
        _sbss = .;
        *(.sbss)
        *(.sbss.*)
        *(.bss)
        *(.bss.*)
        *(COMMON)
        . = ALIGN(4);
        _ebss = .;
    } >MEM1

    /* ------------------------------------------------------------------ */
    /* Discard ARM / DWARF exception tables that lld complains about       */
    /* ------------------------------------------------------------------ */
    /DISCARD/ :
    {
        *(.eh_frame)
        *(.eh_frame_hdr)
        *(.ARM.exidx)
        *(.ARM.exidx.*)
    }
}

/* ------------------------------------------------------------------ */
/* TinyGo runtime symbols                                              */
/* ------------------------------------------------------------------ */

/* Heap: starts after .bss (16-byte aligned), ends before the audio buffer. */
_heap_start = ALIGN(_ebss, 16);
_heap_end   = 0x81500000;

/* Globals range used by the conservative GC to find roots. */
_globals_start = _sdata;
_globals_end   = _ebss;

/* Stack: the boot stub sets R1 = _stack_top (stack grows down). */
_stack_top = 0x817BC000;

/* ------------------------------------------------------------------ */
/* Fixed hardware / DMA buffer symbols (ABSOLUTE addresses)            */
/* ------------------------------------------------------------------ */

/* Audio DMA buffer: 64 KB at 0x81500000 (64-byte aligned).           */
_audio_buf  = 0x81500000;

/* GP FIFO ring buffer: 256 KB at 0x81510000 (32-byte aligned).       */
_fifo_buf   = 0x81510000;

/* External Framebuffers in MEM1 (outside GC heap).                   */
_xfb0       = 0x81550000;   /* XFB0: 640×480 YUV422 = 614,400 bytes */
_xfb1       = 0x815E6000;   /* XFB1: 640×480 YUV422 = 614,400 bytes */
