package main

import "fmt"

type Point struct {
	X, Y int
}

func (p *Point) Move(dx, dy int) {
	p.X += dx
	p.Y += dy
}

func makePoint(x, y int) *Point {
	p := Point{X: x, Y: y}
	return &p
}

func divmod(a, b int) (int, int) {
	return a / b, a % b
}

func fib(n int) int {
	if n <= 1 {
		return n
	}
	return fib(n-1) + fib(n-2)
}

func main() {
	defer fmt.Println("deferred cleanup: done!")

	local := Point{X: 10, Y: 20}
	local.Move(5, -3)

	escaped := makePoint(100, 200)
	q, r := divmod(47, 7)

	fmt.Printf("fib(20)=%d local=(%d,%d) escaped=(%d,%d) divmod=%d,%d\n",
		fib(20), local.X, local.Y, escaped.X, escaped.Y, q, r)
}
