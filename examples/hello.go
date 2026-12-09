package main

import "fmt"

func main() {
	name := "ZeroGo"
	fmt.Println("Hello from", name+"!", "GC-free native Go ELF64")
	fmt.Printf("hex=0x%x dec=%d ok=%t\n", 48879, -42, true)
}
