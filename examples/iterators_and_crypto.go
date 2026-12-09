// ZeroGo v0.8.0 Showcase: Generic Types, Go 1.23-1.27 Range-Over-Func Iterators,
// Buffered I/O, Binary Encoding, Sorting, CRC32 & FIPS-140 SHA-256/SHA-512/HMAC.
package main

import (
	"bufio"
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/sha512"
	"crypto/subtle"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"hash/crc32"
	"io"
	"maps"
	"slices"
	"sort"
	"strings"
	"unicode/utf16"
)

type Pair[A, B any] struct {
	First  A
	Second B
}

func makePair[A, B any](a A, b B) Pair[A, B] {
	return Pair[A, B]{First: a, Second: b}
}

type Task struct {
	Name     string
	Priority int
}

type ByPriority []Task

func (a ByPriority) Len() int           { return len(a) }
func (a ByPriority) Swap(i, j int)      { a[i], a[j] = a[j], a[i] }
func (a ByPriority) Less(i, j int) bool { return a[i].Priority < a[j].Priority }

func main() {
	// 1. Generic structs + by-value struct return
	p := makePair("zerogo", 80)
	fmt.Println("pair:", p.First, p.Second)

	// 2. Go 1.23-1.27 Range-Over-Func Iterators (unmodified Go 1.27.5 slices/iter.go & maps/iter.go)
	nums := []int{30, 10, 50, 20, 40}
	var rev []int
	for i, v := range slices.Backward(nums) {
		if i == 1 {
			break
		}
		rev = append(rev, v)
	}
	fmt.Println("backward:", len(rev), rev[0], rev[1], rev[2])

	sorted := slices.Sorted(slices.Values(nums))
	fmt.Println("sorted_iter:", sorted[0], sorted[2], sorted[4])

	chunkCount := 0
	chunkSum := 0
	for c := range slices.Chunk(sorted, 2) {
		chunkCount++
		chunkSum += c[0]
	}
	fmt.Println("chunks:", chunkCount, chunkSum)

	idxMap := maps.Collect(slices.All([]string{"zero", "one", "two"}))
	sortedKeys := slices.Sorted(maps.Keys(idxMap))
	sortedVals := slices.Sorted(maps.Values(idxMap))
	fmt.Println("maps_iter:", len(idxMap), sortedKeys[0], sortedKeys[2], strings.Join(sortedVals, ","))

	// 3. Unmodified Go 1.27.5 unicode/utf16 (including surrogate pair)
	u16 := utf16.Encode([]rune("Go\U0001F680!"))
	dec := utf16.Decode(u16)
	fmt.Println("utf16:", len(u16), string(dec))

	// 4. Unmodified Go 1.27.5 bufio (Scanner, Reader 4-return collectFragments, Writer)
	wsc := bufio.NewScanner(strings.NewReader("  alpha   beta\tgamma\ndelta  "))
	wsc.Split(bufio.ScanWords)
	var words []string
	for wsc.Scan() {
		words = append(words, wsc.Text())
	}
	fmt.Println("scan_words:", strings.Join(words, "|"))

	br := bufio.NewReader(strings.NewReader("hello,world!"))
	peeked, _ := br.Peek(5)
	s1, _ := br.ReadString(',')
	s2, err := br.ReadString(',')
	fmt.Println("bufio_rd:", string(peeked), s1, s2, err == io.EOF)

	var out bytes.Buffer
	bw := bufio.NewWriterSize(&out, 8)
	bw.WriteString("buffered ")
	bw.WriteString("writer!")
	bw.Flush()
	fmt.Println("bufio_wr:", out.String())

	// 5. Unmodified Go 1.27.5 encoding/binary (varint + ByteOrder)
	var vbuf [32]byte
	n := binary.PutUvarint(vbuf[:], 300)
	uv, um := binary.Uvarint(vbuf[:n])
	sn := binary.PutVarint(vbuf[:], -123456)
	sv, sm := binary.Varint(vbuf[:sn])
	app := binary.AppendUvarint(nil, 987654321)
	rv, rerr := binary.ReadUvarint(bytes.NewReader(app))
	var b8 [8]byte
	binary.BigEndian.PutUint64(b8[:], 0x0102030405060708)
	var bo binary.ByteOrder = binary.LittleEndian
	fmt.Println("binary:", uv, um, sv, sm, rv, rerr == nil, bo.String(), bo.Uint16(b8[:2]))

	// 6. Unmodified Go 1.27.5 sort (Stable + Reverse + SearchInts)
	tasks := []Task{{"deploy", 2}, {"lint", 1}, {"test", 1}, {"release", 3}}
	sort.Stable(ByPriority(tasks))
	fmt.Println("sort_stable:", tasks[0].Name, tasks[1].Name, tasks[2].Name, tasks[3].Name)
	arr := []int{7, 2, 9, 4, 1}
	sort.Ints(arr)
	pos4 := sort.SearchInts(arr, 4)
	sort.Sort(sort.Reverse(sort.IntSlice(arr)))
	fmt.Println("sort_rev:", pos4, arr[0], arr[4])

	// 7. Unmodified Go 1.27.5 hash/crc32 + crypto/sha256 + crypto/sha512 + crypto/hmac + crypto/subtle
	msg := []byte("ZeroGo v0.8.0 standalone zero-GC Go 1.27.5")
	castTab := crc32.MakeTable(crc32.Castagnoli)
	fmt.Println("crc32:", crc32.ChecksumIEEE(msg), crc32.Checksum(msg, castTab))

	s256 := sha256.Sum256(msg)
	s512 := sha512.Sum512(msg)
	fmt.Println("sha256:", hex.EncodeToString(s256[:16]))
	fmt.Println("sha512:", hex.EncodeToString(s512[:16]))

	mac1 := hmac.New(sha256.New, []byte("secret-key"))
	mac1.Write(msg)
	tag1 := mac1.Sum(nil)
	mac2 := hmac.New(sha256.New, []byte("secret-key"))
	mac2.Write(msg[:10])
	mac2.Write(msg[10:])
	tag2 := mac2.Sum(nil)
	fmt.Println("hmac:", hex.EncodeToString(tag1[:16]), hmac.Equal(tag1, tag2), subtle.ConstantTimeSelect(1, 7, 9))
}
