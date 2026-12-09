package main

import (
	"cmp"
	"container/list"
	"container/ring"
	"errors"
	"fmt"
	"hash/adler32"
	"hash/fnv"
	"math/bits"
	"slices"
	"unicode/utf8"
)

var initTrace string

func init() {
	initTrace = "boot"
}

func init() {
	initTrace = initTrace + "->ready"
}

type wrapErr struct {
	msg string
	err error
}

func (w *wrapErr) Error() string { return w.msg + ": " + w.err.Error() }
func (w *wrapErr) Unwrap() error { return w.err }

func describeErr(x any) string {
	switch v := x.(type) {
	case nil:
		return "nil"
	case interface{ Unwrap() error }:
		return "single(" + v.Unwrap().Error() + ")"
	case interface{ Unwrap() []error }:
		return "multi"
	case error:
		return "err(" + v.Error() + ")"
	default:
		return "other"
	}
}

func bounds(a, b int) (lo, hi int) {
	lo = min(a, b)
	hi = max(a, b)
	return
}

func main() {
	// 1. Unmodified upstream Go 1.27 `unicode/utf8`
	s := "Hi Здравей € 🚀!"
	r1, sz1 := utf8.DecodeRuneInString("Здравей")
	r3, sz3 := utf8.DecodeRuneInString("🚀")
	rBad, szBad := utf8.DecodeRuneInString("\xffok")
	var enc [4]byte
	en := utf8.EncodeRune(enc[:], '€')
	longASCII := "abcdefghijklmnopqrstuvwxyz0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	fmt.Printf("utf8: r1=(%d,%d) r3=(%d,%d) bad=(%d,%d) enc=%d cnt=%d valid=(%t,%t,%t)\n",
		r1, sz1, r3, sz3, rBad, szBad, en, utf8.RuneCountInString(s),
		utf8.ValidString(s), utf8.Valid([]byte(longASCII)), utf8.ValidString("\xff"))

	// 2. Unmodified upstream Go 1.27 `cmp` (generics + SSE2 float64 NaN + variadic Or)
	zero := 0.0
	nan := zero / zero
	negZero := -zero
	fmt.Printf("cmp: int=(%t,%d,%d) str=(%t,%s) f64=(%t,%t,%d,%d,%d)\n",
		cmp.Less(3, 5), cmp.Compare(9, 5), cmp.Or(0, 0, 42),
		cmp.Less("abc", "abd"), cmp.Or("", "zerogo"),
		cmp.Less(nan, 1.0), cmp.Less(negZero, zero),
		cmp.Compare(nan, nan), cmp.Compare(nan, 0.0), cmp.Compare(negZero, zero))

	// 3. Unmodified upstream Go 1.27 `slices` (generic PDQSort + BinarySearch + Min/Max)
	nums := []int{42, 7, 99, 1, 13, 55, 7, 3, 88, 21, 5, 34, 2, 18, 61, 9, 4}
	slices.Sort(nums)
	idx, found := slices.BinarySearch(nums, 42)
	words := []string{"zerogo", "fincore", "go1.27", "alpha", "omega"}
	slices.Sort(words)
	fmt.Printf("slices: sorted=%t idx42=(%d,%t) min=%d max=%d w=(%s..%s)\n",
		slices.IsSorted(nums), idx, found, slices.Min(nums), slices.Max(nums), words[0], words[len(words)-1])

	// 4. Unmodified upstream Go 1.27 `math/bits` + `hash/fnv` + `hash/adler32`
	sum, carry := bits.Add64(0xFFFFFFFFFFFFFFFF, 5, 0)
	h64 := fnv.New64a()
	_, _ = h64.Write([]byte("zerogo-native-go1.27"))
	fmt.Printf("bits+hash: ones=%d len=%d rev8=%d add=(%d,%d) fnv64a=%d adler32=%d\n",
		bits.OnesCount64(0xF0F0F0F0), bits.Len64(1024), bits.Reverse8(0xB3),
		sum, carry, h64.Sum64(), adler32.Checksum([]byte("zerogo-native-go1.27")))

	// 5. Unmodified upstream Go 1.27 `errors` (errors.go + join.go) + type switches
	e1 := errors.New("root")
	w := &wrapErr{msg: "wrap", err: e1}
	j := errors.Join(e1, nil, errors.New("tail"))
	fmt.Printf("errors: sw=(%s|%s|%s|%s)\n", describeErr(nil), describeErr(e1), describeErr(w), describeErr(j))

	// 6. Unmodified upstream Go 1.27 `container/list` + `container/ring` + `init()` + named returns
	l := list.New()
	l.PushBack(10)
	l.PushBack(20)
	l.PushFront(5)
	sumL := 0
	for e := l.Front(); e != nil; e = e.Next() {
		if v, ok := e.Value.(int); ok {
			sumL += v
		}
	}
	r := ring.New(4)
	for i := 0; i < 4; i++ {
		r.Value = (i + 1) * 10
		r = r.Next()
	}
	rv, _ := r.Move(2).Value.(int)
	lo, hi := bounds(99, 12)
	fmt.Printf("misc: init=%s bounds=(%d,%d) list=(%d,%d) ring=%d\n", initTrace, lo, hi, l.Len(), sumL, rv)
}
