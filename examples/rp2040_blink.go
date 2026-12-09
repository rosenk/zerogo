// Unmodified standard Go bare-metal Raspberry Pi Pico (RP2040 / Cortex-M0+) firmware.
// Compiles directly to a bootable `.uf2` image via:
//   zerogo build --target=rp2040 --no-heap -v -o pico_blink.uf2 examples/rp2040_blink.go
package main

import "unsafe"

const (
	// RP2040 IO_BANK0 & SIO hardware register addresses (RP2040 Datasheet §2.3.1, §2.19.6)
	gpio25Ctrl   uintptr = 0x400140CC // IO_BANK0 GPIO25_CTRL (FUNCSEL = 5 -> SIO)
	sioGpioOeSet uintptr = 0xD0000024 // SIO GPIO_OE_SET
	sioGpioOut   uintptr = 0xD0000010 // SIO GPIO_OUT
	sioGpioXor   uintptr = 0xD000001C // SIO GPIO_OUT_XOR
	ledMask      uint32  = 1 << 25    // Onboard Pico LED on GPIO 25
)

var blinkCount uint32

func delayCycles(n uint32) uint32 {
	var acc uint32 = 0
	for i := uint32(0); i < n; i++ {
		acc = acc + i
	}
	return acc
}

func main() {
	// Select SIO function (5) for GPIO 25 and enable output driver
	ctrl := (*uint32)(unsafe.Pointer(gpio25Ctrl))
	*ctrl = 5

	oeSet := (*uint32)(unsafe.Pointer(sioGpioOeSet))
	*oeSet = ledMask

	out := (*uint32)(unsafe.Pointer(sioGpioOut))
	xor := (*uint32)(unsafe.Pointer(sioGpioXor))
	*out = ledMask

	for step := uint32(0); step < 10; step++ {
		_ = delayCycles(1000)
		*xor = ledMask
		blinkCount = blinkCount + 1
	}
}
