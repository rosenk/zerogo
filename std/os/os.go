// Pure-Go os package for ZeroGo, backed by Linux x86-64 syscalls (zero libc, zero GC).
// *os.File implements io.ReadWriteCloser and is automatically protected by ZeroGo's
// path-sensitive linear resource checker ([ZGO-E001] leak / [ZGO-E005] double-close).
package os

import (
	"errors"
	"io"
	"syscall"
)

const (
	O_RDONLY int = syscall.O_RDONLY
	O_WRONLY int = syscall.O_WRONLY
	O_RDWR   int = syscall.O_RDWR
	O_APPEND int = syscall.O_APPEND
	O_CREATE int = syscall.O_CREAT
	O_EXCL   int = syscall.O_EXCL
	O_TRUNC  int = syscall.O_TRUNC
)

type FileMode uint32

var (
	ErrInvalid    = errors.New("invalid argument")
	ErrPermission = errors.New("permission denied")
	ErrExist      = errors.New("file already exists")
	ErrNotExist   = errors.New("file does not exist")
	ErrClosed     = errors.New("file already closed")
)

type File struct {
	fd     int
	name   string
	closed bool
}

var (
	Stdin  = &File{fd: 0, name: "/dev/stdin"}
	Stdout = &File{fd: 1, name: "/dev/stdout"}
	Stderr = &File{fd: 2, name: "/dev/stderr"}
	Args   = initArgs()
)

func initArgs() []string {
	argc, argv, _ := syscall.ProcArgs()
	if argc <= 0 || argv == 0 {
		return nil
	}
	out := make([]string, 0, argc)
	for i := 0; i < argc; i++ {
		s, ok := syscall.CstrAt(argv, i)
		if !ok {
			break
		}
		out = append(out, s)
	}
	return out
}

func mapErr(err error) error {
	if err == nil {
		return nil
	}
	if e, ok := err.(syscall.Errno); ok {
		switch e {
		case syscall.ENOENT:
			return ErrNotExist
		case syscall.EEXIST:
			return ErrExist
		case syscall.EACCES, syscall.EPERM:
			return ErrPermission
		case syscall.EINVAL:
			return ErrInvalid
		}
	}
	return err
}

func OpenFile(name string, flag int, perm FileMode) (*File, error) {
	fd, err := syscall.Open(name, flag, uint32(perm))
	if err != nil {
		return nil, mapErr(err)
	}
	return &File{fd: fd, name: name}, nil
}

func Open(name string) (*File, error) {
	return OpenFile(name, O_RDONLY, 0)
}

func Create(name string) (*File, error) {
	return OpenFile(name, O_RDWR|O_CREATE|O_TRUNC, 0666)
}

func (f *File) Name() string {
	return f.name
}

func (f *File) Fd() uintptr {
	if f == nil || f.closed {
		return ^uintptr(0)
	}
	return uintptr(f.fd)
}

func (f *File) Read(b []byte) (int, error) {
	if f == nil || f.closed {
		return 0, ErrClosed
	}
	if len(b) == 0 {
		return 0, nil
	}
	n, err := syscall.Read(f.fd, b)
	if err != nil {
		return 0, mapErr(err)
	}
	if n == 0 {
		return 0, io.EOF
	}
	return n, nil
}

func (f *File) Write(b []byte) (int, error) {
	if f == nil || f.closed {
		return 0, ErrClosed
	}
	total := 0
	for total < len(b) {
		n, err := syscall.Write(f.fd, b[total:])
		if err != nil {
			return total, mapErr(err)
		}
		if n <= 0 {
			return total, io.ErrShortWrite
		}
		total += n
	}
	return total, nil
}

func (f *File) WriteString(s string) (int, error) {
	return f.Write([]byte(s))
}

func (f *File) Close() error {
	if f == nil || f.closed {
		return ErrClosed
	}
	f.closed = true
	return mapErr(syscall.Close(f.fd))
}

func ReadFile(name string) ([]byte, error) {
	f, err := Open(name)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var out []byte
	var buf [4096]byte
	for {
		n, rerr := f.Read(buf[:])
		if n > 0 {
			out = append(out, buf[:n]...)
		}
		if rerr == io.EOF {
			return out, nil
		}
		if rerr != nil {
			return out, rerr
		}
	}
}

func WriteFile(name string, data []byte, perm FileMode) error {
	f, err := OpenFile(name, O_WRONLY|O_CREATE|O_TRUNC, perm)
	if err != nil {
		return err
	}
	_, werr := f.Write(data)
	cerr := f.Close()
	if werr != nil {
		return werr
	}
	return cerr
}

func Remove(name string) error {
	return mapErr(syscall.Unlink(name))
}

func Mkdir(name string, perm FileMode) error {
	return mapErr(syscall.Mkdir(name, uint32(perm)))
}

func Getpid() int {
	return syscall.Getpid()
}

func Exit(code int) {
	syscall.Exit(code)
}

func LookupEnv(key string) (string, bool) {
	_, _, envp := syscall.ProcArgs()
	if envp == 0 || len(key) == 0 {
		return "", false
	}
	for i := 0; ; i++ {
		ent, ok := syscall.CstrAt(envp, i)
		if !ok {
			return "", false
		}
		if len(ent) > len(key) && ent[len(key)] == '=' && ent[:len(key)] == key {
			return ent[len(key)+1:], true
		}
	}
}

func Getenv(key string) string {
	v, _ := LookupEnv(key)
	return v
}

func Environ() []string {
	_, _, envp := syscall.ProcArgs()
	if envp == 0 {
		return nil
	}
	var out []string
	for i := 0; ; i++ {
		ent, ok := syscall.CstrAt(envp, i)
		if !ok {
			return out
		}
		out = append(out, ent)
	}
}
