// Real Linux file I/O, CLI args, env vars, monotonic clock, and deep
// principle-based typestate verification (`sync.Mutex` + custom `Guard`).
package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"sync"
	"time"
)

type Guard struct {
	active int
	count  int
}

func (g *Guard) Acquire() { g.active = 1 }
func (g *Guard) Release() { g.active = 0 }

func bumpProtected(mu *sync.Mutex, g *Guard, acc *int, delta int) int {
	mu.Lock()
	defer mu.Unlock()
	g.Acquire()
	defer g.Release()
	*acc += delta
	g.count++
	return *acc
}

func writeAndHash(path string, content string) (string, int, error) {
	f, err := os.Create(path)
	if err != nil {
		return "", 0, err
	}
	defer f.Close()

	n, err := f.WriteString(content)
	if err != nil {
		return "", 0, err
	}
	return content, n, nil
}

func main() {
	path := "/tmp/zerogo_v010_demo.txt"
	payload := "ZeroGo v0.10.0: pure Linux syscalls + inferred typestate!\n"

	_, written, err := writeAndHash(path, payload)
	if err != nil {
		fmt.Println("write err:", err.Error())
		os.Exit(1)
	}

	got, err := os.ReadFile(path)
	if err != nil {
		fmt.Println("read err:", err.Error())
		os.Exit(1)
	}
	sum := sha256.Sum256(got)

	if err := os.Remove(path); err != nil {
		fmt.Println("remove err:", err.Error())
		os.Exit(1)
	}

	// Verify missing file returns error cleanly
	_, missErr := os.Open(path)

	// CLI args (count + any extra user args) & environment lookup
	extraArgs := len(os.Args) - 1
	envVal, envOk := os.LookupEnv("ZEROGO_DEMO_ENV")

	// Time & monotonic duration arithmetic
	t0 := time.Now()
	time.Sleep(2 * time.Millisecond)
	elapsed := time.Since(t0)
	epoch := time.Unix(1700000000, 500000000)
	epochPlus := epoch.Add(90 * time.Second)

	// Inferred 2-state typestate verified on BOTH sync.Mutex and custom Guard
	var mu sync.Mutex
	var g Guard
	total := 0
	bumpProtected(&mu, &g, &total, 17)
	bumpProtected(&mu, &g, &total, 25)

	fmt.Println("written:", written, "read:", len(got), "match:", string(got) == payload)
	fmt.Println("sha256:", hex.EncodeToString(sum[:]))
	fmt.Println("removedMissingErr:", missErr != nil)
	fmt.Println("extraArgs:", extraArgs, "envOk:", envOk, "envVal:", envVal)
	fmt.Println("clockOk:", t0.Unix() > 1700000000, "sleptMs>=1:", elapsed.Milliseconds() >= 1)
	fmt.Println("epochDiffSec:", int64(epochPlus.Sub(epoch)/time.Second), "after:", epochPlus.After(epoch))
	fmt.Println("guarded:", total, "guardUses:", g.count)
}
