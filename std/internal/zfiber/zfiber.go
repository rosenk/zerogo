// Package zfiber implements a zero-GC cooperative M:1/M:N epoll fiber scheduler
// and channel runtime over one-shot delimited continuations (modeled directly
// after FinCore's algebraic `Sched` effect and `std/fiber/fiber.fc`).
package zfiber

import "syscall"

const (
	maxFibers   = 128
	stackSize   = 65536 // 64 KiB per fiber (demand-paged by Linux mmap)
	opYield     = 1
	opWaitFD    = 2
	mainWaitTag = 0xFFFF

	stateFree   = 0
	stateReady  = 1
	stateWaitFD = 2
)

// Compiler intrinsics lowered to OpEffect (Aux=1..5) in gomir/lower.fc -> gocodegen/rt_eff.fc.
func contStart(contPtr uintptr, stackTop uintptr, fn func()) uint64 { return 0 }
func contYield(op uint64, arg0 uint64, arg1 uint64) uint64          { return 0 }
func contResume(contPtr uintptr, resumeVal uint64) uint64           { return 0 }
func memCopy(dst uintptr, src uintptr, n uintptr)                   {}
func memZero(dst uintptr, n uintptr)                                {}
func addrOfU64(p *uint64) uintptr                                   { return 0 }
func sliceDataPtr(b []byte) uintptr                                 { return 0 }

type fiberSlot struct {
	state     int
	started   bool
	waitFD    int
	resumeVal uint64
	fn        func()
	cont      [20]uint64
}

var (
	inited         bool
	epfd           int
	stackSlab      uintptr
	slots          [maxFibers]fiberSlot
	readyRing      [maxFibers * 2]int
	readyHead      int
	readyTail      int
	readyCount     int
	activeCount    int
	waitFDCount    int
	highWater      int
	inFiber        bool
	curSlot        int
	mainWaitFD     int
	mainWaitDone   bool
	mainWaitRes    int
)

func ensureInit() {
	if inited {
		return
	}
	inited = true
	mainWaitFD = -1
	fd, err := syscall.EpollCreate1(syscall.EPOLL_CLOEXEC)
	if err == nil {
		epfd = fd
	} else {
		epfd = -1
	}
	slab, merr := syscall.MmapAnon(uintptr(maxFibers * stackSize))
	if merr == nil {
		stackSlab = slab
	}
}

func pushReady(slot int) {
	if readyCount >= len(readyRing) {
		return
	}
	readyRing[readyTail] = slot
	readyTail++
	if readyTail >= len(readyRing) {
		readyTail = 0
	}
	readyCount++
}

func popReady() (int, bool) {
	if readyCount == 0 {
		return 0, false
	}
	slot := readyRing[readyHead]
	readyHead++
	if readyHead >= len(readyRing) {
		readyHead = 0
	}
	readyCount--
	return slot, true
}

func epollArm(fd int, events uint32, tag uint64) error {
	if epfd < 0 || fd < 0 {
		return syscall.EBADF
	}
	ev := events | syscall.EPOLLONESHOT
	err := syscall.EpollCtl(epfd, syscall.EPOLL_CTL_ADD, fd, ev, tag)
	if err == syscall.EEXIST {
		err = syscall.EpollCtl(epfd, syscall.EPOLL_CTL_MOD, fd, ev, tag)
	}
	return err
}

// Spawn schedules `fn` as a lightweight cooperative fiber (goroutine).
func Spawn(fn func()) {
	if fn == nil {
		return
	}
	ensureInit()
	slot := -1
	for i := 0; i < maxFibers; i++ {
		if slots[i].state == stateFree {
			slot = i
			break
		}
	}
	if slot < 0 {
		// All slots busy: step scheduler until one finishes.
		for slot < 0 {
			if !Step(true) {
				return
			}
			for i := 0; i < maxFibers; i++ {
				if slots[i].state == stateFree {
					slot = i
					break
				}
			}
		}
	}
	if slot+1 > highWater {
		highWater = slot + 1
	}
	slots[slot].state = stateReady
	slots[slot].started = false
	slots[slot].waitFD = -1
	slots[slot].resumeVal = 0
	slots[slot].fn = fn
	activeCount++
	pushReady(slot)
}

func pollEpoll(timeoutMs int) int {
	if epfd < 0 {
		return 0
	}
	var evBuf [32 * 12]byte
	n, err := syscall.EpollWait(epfd, evBuf[:], 32, timeoutMs)
	if err != nil || n <= 0 {
		return 0
	}
	woken := 0
	for i := 0; i < n; i++ {
		off := i * 12
		tag := uint64(evBuf[off+4]) |
			(uint64(evBuf[off+5]) << 8) |
			(uint64(evBuf[off+6]) << 16) |
			(uint64(evBuf[off+7]) << 24) |
			(uint64(evBuf[off+8]) << 32) |
			(uint64(evBuf[off+9]) << 40) |
			(uint64(evBuf[off+10]) << 48) |
			(uint64(evBuf[off+11]) << 56)
		if tag == mainWaitTag {
			mainWaitDone = true
			mainWaitRes = 0
			mainWaitFD = -1
			woken++
		} else if tag < uint64(maxFibers) {
			sl := int(tag)
			if slots[sl].state == stateWaitFD {
				slots[sl].state = stateReady
				slots[sl].waitFD = -1
				slots[sl].resumeVal = 0
				if waitFDCount > 0 {
					waitFDCount--
				}
				pushReady(sl)
				woken++
			}
		}
	}
	return woken
}

// Step runs one ready fiber quantum or polls epoll for ready file descriptors.
func Step(allowBlock bool) bool {
	ensureInit()
	// Non-blocking epoll harvest first so newly ready I/O fibers get scheduled promptly.
	if waitFDCount > 0 || mainWaitFD >= 0 {
		pollEpoll(0)
	}
	if slot, ok := popReady(); ok {
		slots[slot].state = stateReady
		inFiber = true
		curSlot = slot
		var op uint64
		cptr := addrOfU64(&slots[slot].cont[0])
		if !slots[slot].started {
			slots[slot].started = true
			stackTop := stackSlab + uintptr(slot+1)*uintptr(stackSize)
			op = contStart(cptr, stackTop, slots[slot].fn)
		} else {
			op = contResume(cptr, slots[slot].resumeVal)
		}
		inFiber = false

		if op == 0 {
			slots[slot].state = stateFree
			slots[slot].started = false
			slots[slot].waitFD = -1
			slots[slot].fn = nil
			if activeCount > 0 {
				activeCount--
			}
		} else if op == opYield {
			slots[slot].state = stateReady
			slots[slot].resumeVal = 0
			pushReady(slot)
		} else if op == opWaitFD {
			wfd := int(slots[slot].cont[4])
			wev := uint32(slots[slot].cont[5])
			slots[slot].state = stateWaitFD
			slots[slot].waitFD = wfd
			waitFDCount++
			if err := epollArm(wfd, wev, uint64(slot)); err != nil {
				slots[slot].state = stateReady
				slots[slot].waitFD = -1
				slots[slot].resumeVal = 1
				if waitFDCount > 0 {
					waitFDCount--
				}
				pushReady(slot)
			}
		}
		return true
	}

	if allowBlock && (waitFDCount > 0 || mainWaitFD >= 0) {
		pollEpoll(10)
		return true
	}
	return false
}

// Yield cooperatively yields execution to the next ready fiber.
func Yield() {
	if inFiber {
		_ = contYield(opYield, 0, 0)
		return
	}
	ensureInit()
	if !Step(true) {
		_ = syscall.Nanosleep(0, 100000)
	}
}

// WaitFD suspends the current fiber (or steps scheduler on main) until fd is ready
// for `events` (EPOLLIN / EPOLLOUT) or woken by WakeFD (returns non-zero if closed).
func WaitFD(fd int, events uint32) int {
	ensureInit()
	if inFiber {
		return int(contYield(opWaitFD, uint64(fd), uint64(events)))
	}
	mainWaitFD = fd
	mainWaitDone = false
	mainWaitRes = 0
	if err := epollArm(fd, events, mainWaitTag); err != nil {
		mainWaitFD = -1
		return 1
	}
	for !mainWaitDone {
		if !Step(true) {
			break
		}
	}
	mainWaitFD = -1
	return mainWaitRes
}

// WakeFD immediately wakes any fiber (or main) waiting on fd (e.g. on Close()).
func WakeFD(fd int) {
	if !inited || fd < 0 {
		return
	}
	if epfd >= 0 {
		_ = syscall.EpollCtl(epfd, syscall.EPOLL_CTL_DEL, fd, 0, 0)
	}
	if mainWaitFD == fd {
		mainWaitDone = true
		mainWaitRes = 1
		mainWaitFD = -1
	}
	for i := 0; i < highWater; i++ {
		if slots[i].state == stateWaitFD && slots[i].waitFD == fd {
			slots[i].state = stateReady
			slots[i].waitFD = -1
			slots[i].resumeVal = 1
			if waitFDCount > 0 {
				waitFDCount--
			}
			pushReady(i)
		}
	}
}
