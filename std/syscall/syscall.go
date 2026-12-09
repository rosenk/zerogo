// Pure-Go Linux x86-64 syscall package for ZeroGo (zero libc, zero GC).
package syscall

const (
	// Linux x86-64 syscall numbers
	SYS_READ          uintptr = 0
	SYS_WRITE         uintptr = 1
	SYS_OPEN          uintptr = 2
	SYS_CLOSE         uintptr = 3
	SYS_LSEEK         uintptr = 8
	SYS_MMAP          uintptr = 9
	SYS_MUNMAP        uintptr = 11
	SYS_NANOSLEEP     uintptr = 35
	SYS_GETPID        uintptr = 39
	SYS_SOCKET        uintptr = 41
	SYS_CONNECT       uintptr = 42
	SYS_ACCEPT        uintptr = 43
	SYS_SHUTDOWN      uintptr = 48
	SYS_BIND          uintptr = 49
	SYS_LISTEN        uintptr = 50
	SYS_GETSOCKNAME   uintptr = 51
	SYS_GETPEERNAME   uintptr = 52
	SYS_SETSOCKOPT    uintptr = 54
	SYS_GETSOCKOPT    uintptr = 55
	SYS_EXIT          uintptr = 60
	SYS_GETCWD        uintptr = 79
	SYS_MKDIR         uintptr = 83
	SYS_RMDIR         uintptr = 84
	SYS_UNLINK        uintptr = 87
	SYS_CLOCK_GETTIME uintptr = 228
	SYS_EXIT_GROUP    uintptr = 231
	SYS_EPOLL_WAIT    uintptr = 232
	SYS_EPOLL_CTL     uintptr = 233
	SYS_OPENAT        uintptr = 257
	SYS_ACCEPT4       uintptr = 288
	SYS_EPOLL_CREATE1 uintptr = 291

	// Socket constants (Linux x86-64)
	AF_INET       int = 2
	SOCK_STREAM   int = 1
	SOCK_DGRAM    int = 2
	SOCK_NONBLOCK int = 0x800
	SOCK_CLOEXEC  int = 0x80000
	SOL_SOCKET    int = 1
	SO_REUSEADDR  int = 2
	SO_ERROR      int = 4
	SHUT_RD       int = 0
	SHUT_WR       int = 1
	SHUT_RDWR     int = 2

	// Epoll constants (Linux x86-64)
	EPOLLIN       uint32 = 1
	EPOLLOUT      uint32 = 4
	EPOLLERR      uint32 = 8
	EPOLLHUP      uint32 = 16
	EPOLLONESHOT  uint32 = 0x40000000
	EPOLL_CLOEXEC int    = 0x80000
	EPOLL_CTL_ADD int    = 1
	EPOLL_CTL_DEL int    = 2
	EPOLL_CTL_MOD int    = 3

	// Open flags (Linux)
	O_RDONLY int = 0x0
	O_WRONLY int = 0x1
	O_RDWR   int = 0x2
	O_CREAT  int = 0x40
	O_EXCL   int = 0x80
	O_TRUNC  int = 0x200
	O_APPEND int = 0x400

	// Clock IDs
	CLOCK_REALTIME  int32 = 0
	CLOCK_MONOTONIC int32 = 1

	// Common Linux errno values
	EPERM   Errno = 1
	ENOENT  Errno = 2
	EINTR   Errno = 4
	EIO     Errno = 5
	EBADF   Errno = 9
	EAGAIN  Errno = 11
	ENOMEM  Errno = 12
	EACCES  Errno = 13
	EEXIST  Errno = 17
	ENOTDIR Errno = 20
	EISDIR  Errno = 21
	EINVAL  Errno = 22
	ENOSPC       Errno = 28
	EROFS        Errno = 30
	EPIPE        Errno = 32
	EADDRINUSE   Errno = 98
	ECONNABORTED Errno = 103
	ECONNRESET   Errno = 104
	ETIMEDOUT    Errno = 110
	ECONNREFUSED Errno = 111
	EINPROGRESS  Errno = 115
)

// Errno is an unsigned integer describing a Linux system call error condition.
type Errno uintptr

func (e Errno) Error() string {
	switch e {
	case 0:
		return "errno 0"
	case EPERM:
		return "operation not permitted"
	case ENOENT:
		return "no such file or directory"
	case EINTR:
		return "interrupted system call"
	case EIO:
		return "input/output error"
	case EBADF:
		return "bad file descriptor"
	case EAGAIN:
		return "resource temporarily unavailable"
	case ENOMEM:
		return "cannot allocate memory"
	case EACCES:
		return "permission denied"
	case EEXIST:
		return "file exists"
	case ENOTDIR:
		return "not a directory"
	case EISDIR:
		return "is a directory"
	case EINVAL:
		return "invalid argument"
	case ENOSPC:
		return "no space left on device"
	case EROFS:
		return "read-only file system"
	case EPIPE:
		return "broken pipe"
	case EADDRINUSE:
		return "address already in use"
	case ECONNABORTED:
		return "software caused connection abort"
	case ECONNRESET:
		return "connection reset by peer"
	case ETIMEDOUT:
		return "connection timed out"
	case ECONNREFUSED:
		return "connection refused"
	case EINPROGRESS:
		return "operation now in progress"
	}
	return "syscall error"
}

// Compiler intrinsics lowered to OpSyscall (Aux=0..3) in gomir/lower.fc.
func rawSyscall6(trap, a1, a2, a3, a4, a5, a6 uintptr) (r1, r2 uintptr, err Errno) {
	return 0, 0, EINVAL
}

func slicePtr(b []byte) uintptr {
	return 0
}

func procArgs() (argc int, argv uintptr, envp uintptr) {
	return 0, 0, 0
}

func cstrAt(arrPtr uintptr, idx int) (s string, ok bool) {
	return "", false
}

// Syscall6 invokes the Linux x86-64 syscall trap with up to 6 arguments.
func Syscall6(trap, a1, a2, a3, a4, a5, a6 uintptr) (r1, r2 uintptr, err Errno) {
	return rawSyscall6(trap, a1, a2, a3, a4, a5, a6)
}

// Syscall invokes the Linux x86-64 syscall trap with up to 3 arguments.
func Syscall(trap, a1, a2, a3 uintptr) (r1, r2 uintptr, err Errno) {
	return rawSyscall6(trap, a1, a2, a3, 0, 0, 0)
}

// RawSyscall invokes the Linux x86-64 syscall trap with up to 3 arguments.
func RawSyscall(trap, a1, a2, a3 uintptr) (r1, r2 uintptr, err Errno) {
	return rawSyscall6(trap, a1, a2, a3, 0, 0, 0)
}

// RawSyscall6 invokes the Linux x86-64 syscall trap with up to 6 arguments.
func RawSyscall6(trap, a1, a2, a3, a4, a5, a6 uintptr) (r1, r2 uintptr, err Errno) {
	return rawSyscall6(trap, a1, a2, a3, a4, a5, a6)
}

// ProcArgs returns the process startup argc, argv, and envp captured in _start.
func ProcArgs() (int, uintptr, uintptr) {
	return procArgs()
}

// CstrAt reads the NUL-terminated C string at index idx in a C pointer array.
func CstrAt(arrPtr uintptr, idx int) (string, bool) {
	return cstrAt(arrPtr, idx)
}

func cstringBytes(s string) ([]byte, error) {
	for i := 0; i < len(s); i++ {
		if s[i] == 0 {
			return nil, EINVAL
		}
	}
	b := make([]byte, len(s)+1)
	copy(b, s)
	b[len(s)] = 0
	return b, nil
}

func Open(path string, mode int, perm uint32) (int, error) {
	p, err := cstringBytes(path)
	if err != nil {
		return -1, err
	}
	// AT_FDCWD = -100 on Linux
	atFdCwd := ^uintptr(99)
	r1, _, e1 := rawSyscall6(SYS_OPENAT, atFdCwd, slicePtr(p), uintptr(mode), uintptr(perm), 0, 0)
	if e1 != 0 {
		return -1, e1
	}
	return int(r1), nil
}

func Read(fd int, p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	r1, _, e1 := rawSyscall6(SYS_READ, uintptr(fd), slicePtr(p), uintptr(len(p)), 0, 0, 0)
	if e1 != 0 {
		return 0, e1
	}
	return int(r1), nil
}

func Write(fd int, p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	r1, _, e1 := rawSyscall6(SYS_WRITE, uintptr(fd), slicePtr(p), uintptr(len(p)), 0, 0, 0)
	if e1 != 0 {
		return 0, e1
	}
	return int(r1), nil
}

func Close(fd int) error {
	_, _, e1 := rawSyscall6(SYS_CLOSE, uintptr(fd), 0, 0, 0, 0, 0)
	if e1 != 0 {
		return e1
	}
	return nil
}

func Unlink(path string) error {
	p, err := cstringBytes(path)
	if err != nil {
		return err
	}
	_, _, e1 := rawSyscall6(SYS_UNLINK, slicePtr(p), 0, 0, 0, 0, 0)
	if e1 != 0 {
		return e1
	}
	return nil
}

func Mkdir(path string, mode uint32) error {
	p, err := cstringBytes(path)
	if err != nil {
		return err
	}
	_, _, e1 := rawSyscall6(SYS_MKDIR, slicePtr(p), uintptr(mode), 0, 0, 0, 0)
	if e1 != 0 {
		return e1
	}
	return nil
}

func Getpid() int {
	r1, _, _ := rawSyscall6(SYS_GETPID, 0, 0, 0, 0, 0, 0)
	return int(r1)
}

func Exit(code int) {
	rawSyscall6(SYS_EXIT_GROUP, uintptr(code), 0, 0, 0, 0, 0)
}

func putLeI64(b []byte, v int64) {
	u := uint64(v)
	b[0] = byte(u)
	b[1] = byte(u >> 8)
	b[2] = byte(u >> 16)
	b[3] = byte(u >> 24)
	b[4] = byte(u >> 32)
	b[5] = byte(u >> 40)
	b[6] = byte(u >> 48)
	b[7] = byte(u >> 56)
}

func getLeI64(b []byte) int64 {
	u := uint64(b[0]) |
		uint64(b[1])<<8 |
		uint64(b[2])<<16 |
		uint64(b[3])<<24 |
		uint64(b[4])<<32 |
		uint64(b[5])<<40 |
		uint64(b[6])<<48 |
		uint64(b[7])<<56
	return int64(u)
}

func ClockGettime(clockID int32) (int64, int64, error) {
	var ts [16]byte
	_, _, e1 := rawSyscall6(SYS_CLOCK_GETTIME, uintptr(clockID), slicePtr(ts[:]), 0, 0, 0, 0)
	if e1 != 0 {
		return 0, 0, e1
	}
	return getLeI64(ts[0:8]), getLeI64(ts[8:16]), nil
}

func Nanosleep(sec int64, nsec int64) error {
	var req [16]byte
	putLeI64(req[0:8], sec)
	putLeI64(req[8:16], nsec)
	_, _, e1 := rawSyscall6(SYS_NANOSLEEP, slicePtr(req[:]), 0, 0, 0, 0, 0)
	if e1 != 0 {
		return e1
	}
	return nil
}

func encodeSockaddrInet4(ip [4]byte, port int) [16]byte {
	var sa [16]byte
	sa[0] = byte(AF_INET)
	sa[1] = 0
	sa[2] = byte(port >> 8)
	sa[3] = byte(port)
	sa[4] = ip[0]
	sa[5] = ip[1]
	sa[6] = ip[2]
	sa[7] = ip[3]
	return sa
}

func decodeSockaddrInet4(sa []byte) ([4]byte, int) {
	var ip [4]byte
	if len(sa) < 8 {
		return ip, 0
	}
	port := (int(sa[2]) << 8) | int(sa[3])
	ip[0] = sa[4]
	ip[1] = sa[5]
	ip[2] = sa[6]
	ip[3] = sa[7]
	return ip, port
}

func Socket(domain, typ, proto int) (int, error) {
	r1, _, e1 := rawSyscall6(SYS_SOCKET, uintptr(domain), uintptr(typ), uintptr(proto), 0, 0, 0)
	if e1 != 0 {
		return -1, e1
	}
	return int(r1), nil
}

func SetsockoptInt(fd, level, opt, value int) error {
	var v [4]byte
	v[0] = byte(value)
	v[1] = byte(value >> 8)
	v[2] = byte(value >> 16)
	v[3] = byte(value >> 24)
	_, _, e1 := rawSyscall6(SYS_SETSOCKOPT, uintptr(fd), uintptr(level), uintptr(opt), slicePtr(v[:]), 4, 0)
	if e1 != 0 {
		return e1
	}
	return nil
}

func BindInet4(fd int, ip [4]byte, port int) error {
	sa := encodeSockaddrInet4(ip, port)
	_, _, e1 := rawSyscall6(SYS_BIND, uintptr(fd), slicePtr(sa[:]), 16, 0, 0, 0)
	if e1 != 0 {
		return e1
	}
	return nil
}

func Listen(fd, backlog int) error {
	_, _, e1 := rawSyscall6(SYS_LISTEN, uintptr(fd), uintptr(backlog), 0, 0, 0, 0)
	if e1 != 0 {
		return e1
	}
	return nil
}

func AcceptInet4(fd int) (int, [4]byte, int, error) {
	var sa [16]byte
	var slen [4]byte
	slen[0] = 16
	r1, _, e1 := rawSyscall6(SYS_ACCEPT4, uintptr(fd), slicePtr(sa[:]), slicePtr(slen[:]), uintptr(SOCK_CLOEXEC), 0, 0)
	if e1 != 0 {
		var zero [4]byte
		return -1, zero, 0, e1
	}
	ip, port := decodeSockaddrInet4(sa[:])
	return int(r1), ip, port, nil
}

func ConnectInet4(fd int, ip [4]byte, port int) error {
	sa := encodeSockaddrInet4(ip, port)
	_, _, e1 := rawSyscall6(SYS_CONNECT, uintptr(fd), slicePtr(sa[:]), 16, 0, 0, 0)
	if e1 != 0 {
		return e1
	}
	return nil
}

func GetsocknameInet4(fd int) ([4]byte, int, error) {
	var sa [16]byte
	var slen [4]byte
	slen[0] = 16
	_, _, e1 := rawSyscall6(SYS_GETSOCKNAME, uintptr(fd), slicePtr(sa[:]), slicePtr(slen[:]), 0, 0, 0)
	if e1 != 0 {
		var zero [4]byte
		return zero, 0, e1
	}
	ip, port := decodeSockaddrInet4(sa[:])
	return ip, port, nil
}

func GetpeernameInet4(fd int) ([4]byte, int, error) {
	var sa [16]byte
	var slen [4]byte
	slen[0] = 16
	_, _, e1 := rawSyscall6(SYS_GETPEERNAME, uintptr(fd), slicePtr(sa[:]), slicePtr(slen[:]), 0, 0, 0)
	if e1 != 0 {
		var zero [4]byte
		return zero, 0, e1
	}
	ip, port := decodeSockaddrInet4(sa[:])
	return ip, port, nil
}

func Shutdown(fd, how int) error {
	_, _, e1 := rawSyscall6(SYS_SHUTDOWN, uintptr(fd), uintptr(how), 0, 0, 0, 0)
	if e1 != 0 {
		return e1
	}
	return nil
}

func GetsockoptInt(fd, level, opt int) (int, error) {
	var v [4]byte
	var vlen [4]byte
	vlen[0] = 4
	_, _, e1 := rawSyscall6(SYS_GETSOCKOPT, uintptr(fd), uintptr(level), uintptr(opt), slicePtr(v[:]), slicePtr(vlen[:]), 0)
	if e1 != 0 {
		return 0, e1
	}
	val := int(int32(uint32(v[0]) | (uint32(v[1]) << 8) | (uint32(v[2]) << 16) | (uint32(v[3]) << 24)))
	return val, nil
}

func AcceptInet4Flags(fd int, flags int) (int, [4]byte, int, error) {
	var sa [16]byte
	var slen [4]byte
	slen[0] = 16
	r1, _, e1 := rawSyscall6(SYS_ACCEPT4, uintptr(fd), slicePtr(sa[:]), slicePtr(slen[:]), uintptr(flags), 0, 0)
	if e1 != 0 {
		var zero [4]byte
		return -1, zero, 0, e1
	}
	ip, port := decodeSockaddrInet4(sa[:])
	return int(r1), ip, port, nil
}

func EpollCreate1(flags int) (int, error) {
	r1, _, e1 := rawSyscall6(SYS_EPOLL_CREATE1, uintptr(flags), 0, 0, 0, 0, 0)
	if e1 != 0 {
		return -1, e1
	}
	return int(r1), nil
}

func EpollCtl(epfd, op, fd int, events uint32, data uint64) error {
	// Linux x86-64 struct epoll_event is 12 bytes packed: {u32 events, u64 data}
	var ev [16]byte
	ev[0] = byte(events)
	ev[1] = byte(events >> 8)
	ev[2] = byte(events >> 16)
	ev[3] = byte(events >> 24)
	ev[4] = byte(data)
	ev[5] = byte(data >> 8)
	ev[6] = byte(data >> 16)
	ev[7] = byte(data >> 24)
	ev[8] = byte(data >> 32)
	ev[9] = byte(data >> 40)
	ev[10] = byte(data >> 48)
	ev[11] = byte(data >> 56)
	_, _, e1 := rawSyscall6(SYS_EPOLL_CTL, uintptr(epfd), uintptr(op), uintptr(fd), slicePtr(ev[:]), 0, 0)
	if e1 != 0 {
		return e1
	}
	return nil
}

func EpollWait(epfd int, evBuf []byte, maxEvents int, timeoutMs int) (int, error) {
	r1, _, e1 := rawSyscall6(SYS_EPOLL_WAIT, uintptr(epfd), slicePtr(evBuf), uintptr(maxEvents), uintptr(timeoutMs), 0, 0)
	if e1 != 0 {
		return 0, e1
	}
	return int(r1), nil
}

func MmapAnon(size uintptr) (uintptr, error) {
	// PROT_READ|PROT_WRITE = 3, MAP_PRIVATE|MAP_ANONYMOUS = 0x22, fd = -1
	r1, _, e1 := rawSyscall6(SYS_MMAP, 0, size, 3, 0x22, ^uintptr(0), 0)
	if e1 != 0 {
		return 0, e1
	}
	return r1, nil
}
