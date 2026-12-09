// Pure-Go sort package (Go stdlib API, zero-GC compatible).
package sort

import "math/bits"

type Interface interface {
	Len() int
	Less(i, j int) bool
	Swap(i, j int)
}

func insertionSort(data Interface, a, b int) {
	for i := a + 1; i < b; i++ {
		for j := i; j > a && data.Less(j, j-1); j-- {
			data.Swap(j, j-1)
		}
	}
}

func siftDown(data Interface, lo, hi, first int) {
	root := lo
	for {
		child := 2*root + 1
		if child >= hi {
			break
		}
		if child+1 < hi && data.Less(first+child, first+child+1) {
			child++
		}
		if !data.Less(first+root, first+child) {
			return
		}
		data.Swap(first+root, first+child)
		root = child
	}
}

func heapSort(data Interface, a, b int) {
	first := a
	lo := 0
	hi := b - a
	for i := (hi - 1) / 2; i >= 0; i-- {
		siftDown(data, i, hi, first)
	}
	for i := hi - 1; i >= 0; i-- {
		data.Swap(first, first+i)
		siftDown(data, lo, i, first)
	}
}

func qsortIface(data Interface, lo, hi, depth int) {
	for hi-lo > 12 {
		if depth == 0 {
			heapSort(data, lo, hi)
			return
		}
		depth--
		mid := lo + (hi-lo)/2
		data.Swap(mid, hi-1)
		p := lo
		for j := lo; j < hi-1; j++ {
			if data.Less(j, hi-1) {
				data.Swap(p, j)
				p++
			}
		}
		data.Swap(p, hi-1)
		if p-lo < hi-(p+1) {
			qsortIface(data, lo, p, depth)
			lo = p + 1
		} else {
			qsortIface(data, p+1, hi, depth)
			hi = p
		}
	}
	insertionSort(data, lo, hi)
}

func Sort(data Interface) {
	n := data.Len()
	if n <= 1 {
		return
	}
	limit := bits.Len(uint(n)) * 2
	qsortIface(data, 0, n, limit)
}

func IsSorted(data Interface) bool {
	n := data.Len()
	for i := n - 1; i > 0; i-- {
		if data.Less(i, i-1) {
			return false
		}
	}
	return true
}

func Ints(x []int) {
	qsortInts(x, 0, len(x)-1)
}

func qsortInts(a []int, lo, hi int) {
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
	qsortInts(a, lo, i-1)
	qsortInts(a, i+1, hi)
}

func IntsAreSorted(x []int) bool {
	for i := 1; i < len(x); i++ {
		if x[i] < x[i-1] {
			return false
		}
	}
	return true
}

func Strings(x []string) {
	qsortStrings(x, 0, len(x)-1)
}

func qsortStrings(a []string, lo, hi int) {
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
	qsortStrings(a, lo, i-1)
	qsortStrings(a, i+1, hi)
}

func SearchInts(a []int, x int) int {
	lo := 0
	hi := len(a)
	for lo < hi {
		mid := lo + (hi-lo)/2
		if a[mid] < x {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	return lo
}
