// ZeroGo v0.9.0 Showcase: Generic Receiver Methods, Method Values & Expressions,
// Panic/Recover Stack Unwinding with Defer, fmt.Sprintf/Errorf, CSV, PEM, MD5 & SHA-1.
package main

import (
	"bytes"
	"crypto/md5"
	"crypto/sha1"
	"encoding/csv"
	"encoding/hex"
	"encoding/pem"
	"fmt"
	"io"
	"strings"
	"sync/atomic"
)

type Sizer interface {
	Len() int
}

type Stack[T any] struct {
	items []T
}

func (s *Stack[T]) Push(v T) {
	s.items = append(s.items, v)
}

func (s *Stack[T]) Pop() (T, bool) {
	if s.Len() == 0 {
		var zero T
		return zero, false
	}
	v := s.items[len(s.items)-1]
	s.items = s.items[:len(s.items)-1]
	return v, true
}

func (s *Stack[T]) Len() int {
	return len(s.items)
}

type Counter struct {
	N int
}

func (c *Counter) Add(d int) int {
	c.N += d
	return c.N
}

func (c Counter) Get() int {
	return c.N
}

type AuditLog struct {
	Events []string
}

func (l *AuditLog) Record(e string) {
	l.Events = append(l.Events, e)
}

func (l *AuditLog) Close() {
	l.Record("closed")
}

func deepPanic(depth int, log *AuditLog) {
	defer func() {
		log.Record("unwind")
	}()
	if depth == 0 {
		panic("boom-0.9")
	}
	deepPanic(depth-1, log)
}

func safeRun(log *AuditLog) (msg string, caught bool) {
	defer func() {
		if r := recover(); r != nil {
			caught = true
			if s, ok := r.(string); ok {
				msg = fmt.Sprintf("recovered(%q)", s)
			}
		}
	}()
	defer log.Close()
	deepPanic(2, log)
	return "unreachable", false
}

func applyInt(fn func(int) int, x int) int {
	return fn(x)
}

func main() {
	// 1. Generic receiver methods + interface satisfaction + sync/atomic.Pointer[T]
	var si Stack[int]
	pushExpr := (*Stack[int]).Push
	pushExpr(&si, 10)
	si.Push(20)
	si.Push(30)
	var sz Sizer = &si
	top, ok := si.Pop()
	fmt.Println("stack:", sz.Len(), top, ok)

	var ap atomic.Pointer[int]
	a := 42
	b := 99
	ap.Store(&a)
	old := ap.Swap(&b)
	fmt.Println("atomic_ptr:", *old, *ap.Load(), ap.CompareAndSwap(&b, &a), *ap.Load())

	// 2. Method values (ptr, val snapshot, iface) & method expressions
	var c Counter
	addFn := c.Add
	applyInt(addFn, 5)
	snap := c.Get
	(*Counter).Add(&c, 7)
	var buf bytes.Buffer
	var w io.Writer = &buf
	writeFn := w.Write
	n, _ := writeFn([]byte("iface-mv"))
	fmt.Println("methods:", snap(), Counter.Get(c), (*Counter).Get(&c), n, buf.String())

	// 3. Real defer + panic/recover multi-frame stack unwinding
	var log AuditLog
	rmsg, caught := safeRun(&log)
	fmt.Println("panic_recover:", rmsg, caught, strings.Join(log.Events, "->"))

	// 4. fmt.Sprintf / Errorf / Fprintf
	err := fmt.Errorf("code=%04d msg=%q", 404, "not found")
	var fb bytes.Buffer
	fmt.Fprintf(&fb, "hex=%02x ok=%t", 255, true)
	fmt.Println("fmt:", err.Error(), fb.String())

	// 5. Unmodified Go 1.27.5 encoding/csv
	csvIn := "name,role,note\nAlice,admin,\"hello, world\"\nBob,user,\"line \"\"quoted\"\"\"\n"
	recs, cerr := csv.NewReader(strings.NewReader(csvIn)).ReadAll()
	fmt.Println("csv:", len(recs), cerr == nil, strings.Join(recs[1], "|"), strings.Join(recs[2], "|"))
	var csvOut bytes.Buffer
	csv.NewWriter(&csvOut).WriteAll(recs)
	fmt.Print(csvOut.String())

	// 6. Go 1.27.5 encoding/pem (with ZGO-E001 leak fix)
	blk := &pem.Block{
		Type:    "ZEROGO KEY",
		Headers: map[string]string{"Alg": "SHA-256", "Ver": "0.9.0"},
		Bytes:   []byte("ZeroGo standalone zero-GC PEM"),
	}
	dec, rest := pem.Decode(pem.EncodeToMemory(blk))
	fmt.Println("pem:", dec.Type, dec.Headers["Alg"], dec.Headers["Ver"], string(dec.Bytes), len(rest))

	// 7. Unmodified Go 1.27.5 crypto/md5 & crypto/sha1
	data := []byte("The quick brown fox jumps over the lazy dog")
	m5 := md5.Sum(data)
	s1 := sha1.Sum(data)
	fmt.Println("md5:", hex.EncodeToString(m5[:]))
	fmt.Println("sha1:", hex.EncodeToString(s1[:]))
}
