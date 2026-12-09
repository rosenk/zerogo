package main

import "fmt"

func quicksort(a []int, lo, hi int) {
	if lo >= hi {
		return
	}
	pivot := a[hi]
	i := lo
	for j := lo; j < hi; j++ {
		if a[j] < pivot {
			a[i], a[j] = a[j], a[i]
			i++
		}
	}
	a[i], a[hi] = a[hi], a[i]
	quicksort(a, lo, i-1)
	quicksort(a, i+1, hi)
}

func sumSlice(s []int) int {
	total := 0
	for i := 0; i < len(s); i++ {
		total += s[i]
	}
	return total
}

func main() {
	nums := []int{42, 7, 19, 3, 99, 1, 55, 12, 8, 27}
	nums = append(nums, 64, 0, 33)
	quicksort(nums, 0, len(nums)-1)

	fmt.Print("sorted:")
	for _, v := range nums {
		fmt.Printf(" %d", v)
	}
	fmt.Printf("\nsum=%d len=%d cap=%d\n", sumSlice(nums), len(nums), cap(nums))
}
