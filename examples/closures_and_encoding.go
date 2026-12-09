package main

import (
	"cmp"
	"encoding/base32"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"hash/crc64"
	"maps"
	"math"
	"path"
	"slices"
)

func makeCounter(start int) func() int {
	n := start
	return func() int {
		n++
		return n
	}
}

func classify(x int) int {
	res := 0
	switch x {
	case 1:
		res += 10
		fallthrough
	case 2:
		res += 20
		fallthrough
	default:
		res += 5
	}
	return res
}

func main() {
	// 1. Closures, escaping state, and Go 1.22+ per-iteration loop capture
	c1 := makeCounter(10)
	c2 := makeCounter(100)
	fmt.Println("counters:", c1(), c1(), c2(), c1())

	var fns []func() int
	for i := 0; i < 3; i++ {
		v := (i + 1) * 11
		fns = append(fns, func() int { return v })
	}
	fmt.Println("loop closures:", fns[0](), fns[1](), fns[2]())

	// 2. Unmodified upstream slices.*Func with closures & generic callback inference
	nums := []int{42, 7, 19, 3, 99, 15, 1, 55}
	comps := 0
	slices.SortFunc(nums, func(a, b int) int {
		comps++
		if a > b {
			return -1
		}
		if a < b {
			return 1
		}
		return 0
	})
	fmt.Println("desc:", nums[0], nums[1], nums[len(nums)-1], "comps>0:", comps > 0)
	slices.SortFunc(nums, cmp.Compare)
	fmt.Println("asc:", nums[0], nums[1], nums[len(nums)-1])

	// 3. Unmodified upstream maps package (5-type-param generics + closures)
	m1 := map[string]int{"a": 1, "b": 2, "c": 3}
	m2 := map[string]int{"a": 10, "b": 20, "c": 30}
	fmt.Println("maps.EqualFunc:", maps.EqualFunc(m1, m2, func(a, b int) bool { return a*10 == b }))
	dst := map[string]int{}
	maps.Copy(dst, m1)
	maps.DeleteFunc(dst, func(k string, v int) bool { return v%2 == 0 })
	fmt.Println("maps after DeleteFunc:", len(dst), dst["a"], dst["c"])

	// 4. Unmodified upstream hash/crc64 (sync.OnceFunc + slicing-by-8)
	tabISO := crc64.MakeTable(crc64.ISO)
	tabECMA := crc64.MakeTable(crc64.ECMA)
	big := []byte("The quick brown fox jumps over the lazy dog. 0123456789 ZeroGo v0.7.0 Native!")
	fmt.Println("crc64:", crc64.Checksum(big, tabISO), crc64.Checksum(big, tabECMA))

	// 5. Unmodified upstream path (Clean, Join, Split, Match with 3-value returns)
	fmt.Println("path:", path.Clean("/a/b/../c/./d"), path.Join("usr", "local", "bin"))
	dir, file := path.Split("/opt/zerogo/compiler.go")
	matched, err := path.Match("a/*/c?[0-9]", "a/foo/cx7")
	fmt.Println("split/match:", dir, file, matched, err == nil)

	// 6. Unmodified upstream encoding/base64, encoding/base32, encoding/hex
	enc64 := base64.StdEncoding.EncodeToString([]byte("ZeroGo 1.27!"))
	dec64, err64 := base64.StdEncoding.DecodeString(enc64)
	encURL := base64.RawURLEncoding.EncodeToString([]byte("a?b/c+d"))
	enc32 := base32.StdEncoding.EncodeToString([]byte("ZeroGo"))
	dec32, err32 := base32.StdEncoding.DecodeString(enc32)
	encHex := hex.EncodeToString([]byte{0xDE, 0xAD, 0xBE, 0xEF})
	fmt.Println("b64:", enc64, string(dec64), err64 == nil, "url:", encURL)
	fmt.Println("b32:", enc32, string(dec32), err32 == nil, "hex:", encHex)
	fmt.Print(hex.Dump([]byte("ZeroGo v0.7.0!")))

	// 7. SSE2 float32 + hex float literals + unmodified upstream math + fallthrough
	var f32a float32 = float32(1.5)
	var f32b float32 = float32(2.25)
	fmt.Println("f32/hex:", int((f32a+f32b)*100), math.Float64bits(0x1.8p+3), math.Float32bits(float32(0x1.8p+3)))
	fmt.Println("math:", int(math.Abs(-42.5)*10), math.IsNaN(math.NaN()), math.IsInf(math.Inf(1), 1))
	fmt.Println("fallthrough:", classify(1), classify(2), classify(9))
}
