package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"math/bits"
	"sort"
	"strconv"
	"strings"
)

func main() {
	// 1. errors (official Go 1.27 errors.go + package var init + ordinary error interface)
	err := errors.New("disk full")
	fmt.Printf("err=%s unsupported=%s\n", err.Error(), errors.ErrUnsupported.Error())

	// 2. strings + internal/bytealg
	raw := "  hello,zerogo,world  "
	clean := strings.TrimSpace(raw)
	parts := strings.Split(clean, ",")
	sort.Strings(parts)
	joined := strings.Join(parts, "-")
	upper := strings.ToUpper(strings.ReplaceAll(joined, "world", "go1.27.5"))
	fmt.Printf("strings: %s count=%d has=%t\n", upper, strings.Count(raw, ","), strings.Contains(upper, "ZEROGO"))

	// 3. strings.Builder + bytes.Buffer + io.WriteString (cross-package io.Writer!)
	var sb strings.Builder
	sb.WriteString("A:")
	sb.WriteString(strconv.Itoa(42))
	sb.WriteString(" hex=")
	sb.WriteString(strconv.FormatInt(255, 16))

	var buf bytes.Buffer
	nWritten, wErr := io.WriteString(&buf, sb.String())
	fmt.Printf("io: written=%d errNil=%t eq=%t text=%s\n",
		nWritten, wErr == nil, bytes.Equal(buf.Bytes(), []byte(sb.String())), buf.String())

	// 4. strconv (2-value (int, error) return + error != nil check!)
	v1, e1 := strconv.Atoi("-12345")
	v2, e2 := strconv.Atoi("not-a-number")
	fmt.Printf("atoi: ok=(%d,%t) bad=(%d,%t,%s)\n", v1, e1 == nil, v2, e2 != nil, e2.Error())

	// 5. sort + math/bits
	nums := []int{42, 7, 99, 1, 13, 55}
	sort.Ints(nums)
	idx := sort.SearchInts(nums, 42)
	fmt.Printf("sort: sorted=%t idx42=%d bits=(len=%d,ones=%d)\n",
		sort.IntsAreSorted(nums), idx, bits.Len64(1024), bits.OnesCount64(0xFF0F))
}
