// Unmodified standard Go bare-metal Arduino Micro / Leonardo (ATmega32U4 AVR) firmware.
// Compiles directly to an `avrdude`-flashable Intel HEX `.hex` image via:
//   zerogo build --target=avr --no-heap -v -o micro_blink.hex examples/avr_blink.go
package main

import "unsafe"

const (
	// ATmega32U4 Port B & Port C data-space I/O register addresses
	ddrbAddr  uintptr = 0x24 // DDRB (Data Direction Register B)
	portbAddr uintptr = 0x25 // PORTB (RX LED on PB0)
	ddrcAddr  uintptr = 0x27 // DDRC (Data Direction Register C)
	portcAddr uintptr = 0x28 // PORTC (Built-in LED on PC7)
)

var pulses uint8

func computeMask(pin uint8) uint8 {
	return uint8(1) << pin
}

func main() {
	ddrb := (*uint8)(unsafe.Pointer(ddrbAddr))
	portb := (*uint8)(unsafe.Pointer(portbAddr))
	ddrc := (*uint8)(unsafe.Pointer(ddrcAddr))
	portc := (*uint8)(unsafe.Pointer(portcAddr))

	rxMask := computeMask(0)
	ledMask := computeMask(7)

	*ddrb = rxMask
	*ddrc = ledMask

	var state uint8 = 0
	for i := uint8(0); i < 5; i++ {
		state = state ^ ledMask
		*portc = state
		*portb = rxMask
		pulses = pulses + 1
	}
}
