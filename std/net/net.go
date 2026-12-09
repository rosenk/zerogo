// Pure-Go Linux TCP networking package for ZeroGo (zero libc, zero GC).
// Both Conn and Listener implement Close() error and are automatically protected
// by ZeroGo's path-sensitive linear resource verifier ([ZGO-E001]/[ZGO-E005]).
package net

import (
	"errors"
	"internal/zfiber"
	"io"
	"strconv"
	"strings"
	"syscall"
)

var (
	ErrClosed = errors.New("use of closed network connection")
)

type Addr interface {
	Network() string
	String() string
}

type Conn interface {
	Read(b []byte) (n int, err error)
	Write(b []byte) (n int, err error)
	Close() error
	LocalAddr() Addr
	RemoteAddr() Addr
}

type Listener interface {
	Accept() (Conn, error)
	Close() error
	Addr() Addr
}

type IP []byte

func ParseIP(s string) IP {
	var b [4]byte
	if !parseIPv4Bytes(s, &b) {
		return nil
	}
	return IP{b[0], b[1], b[2], b[3]}
}

func (ip IP) String() string {
	if len(ip) == 4 {
		return strconv.Itoa(int(ip[0])) + "." + strconv.Itoa(int(ip[1])) + "." + strconv.Itoa(int(ip[2])) + "." + strconv.Itoa(int(ip[3]))
	}
	if len(ip) == 16 && ip[10] == 0xff && ip[11] == 0xff {
		return strconv.Itoa(int(ip[12])) + "." + strconv.Itoa(int(ip[13])) + "." + strconv.Itoa(int(ip[14])) + "." + strconv.Itoa(int(ip[15]))
	}
	return "<nil>"
}

type TCPAddr struct {
	IP   IP
	Port int
	Zone string
}

func (a *TCPAddr) Network() string { return "tcp" }

func (a *TCPAddr) String() string {
	if a == nil {
		return "<nil>"
	}
	ipStr := "0.0.0.0"
	if len(a.IP) >= 4 {
		ipStr = a.IP.String()
	}
	return JoinHostPort(ipStr, strconv.Itoa(a.Port))
}

func SplitHostPort(hostport string) (string, string, error) {
	if len(hostport) == 0 {
		return "", "", errors.New("missing port in address")
	}
	if hostport[0] == '[' {
		end := strings.IndexByte(hostport, ']')
		if end < 0 || end+1 >= len(hostport) || hostport[end+1] != ':' {
			return "", "", errors.New("invalid bracketed host:port")
		}
		return hostport[1:end], hostport[end+2:], nil
	}
	i := strings.LastIndexByte(hostport, ':')
	if i < 0 {
		return "", "", errors.New("missing port in address")
	}
	return hostport[:i], hostport[i+1:], nil
}

func JoinHostPort(host, port string) string {
	if strings.IndexByte(host, ':') >= 0 {
		return "[" + host + "]:" + port
	}
	return host + ":" + port
}

func parseIPv4Bytes(s string, out *[4]byte) bool {
	if s == "" {
		out[0], out[1], out[2], out[3] = 0, 0, 0, 0
		return true
	}
	if s == "localhost" {
		out[0], out[1], out[2], out[3] = 127, 0, 0, 1
		return true
	}
	part := 0
	val := 0
	digits := 0
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= '0' && c <= '9' {
			val = val*10 + int(c-'0')
			digits++
			if val > 255 || digits > 3 {
				return false
			}
		} else if c == '.' {
			if digits == 0 || part >= 3 {
				return false
			}
			out[part] = byte(val)
			part++
			val = 0
			digits = 0
		} else {
			return false
		}
	}
	if digits == 0 || part != 3 {
		return false
	}
	out[3] = byte(val)
	return true
}

func resolveTCPAddr4(address string) ([4]byte, int, error) {
	var ip [4]byte
	host, portStr, err := SplitHostPort(address)
	if err != nil {
		return ip, 0, err
	}
	if !parseIPv4Bytes(host, &ip) {
		return ip, 0, errors.New("unsupported or invalid IPv4 host: " + host)
	}
	port, err := strconv.Atoi(portStr)
	if err != nil || port < 0 || port > 65535 {
		return ip, 0, errors.New("invalid port: " + portStr)
	}
	return ip, port, nil
}

type TCPConn struct {
	fd     int
	laddr  *TCPAddr
	raddr  *TCPAddr
	closed bool
}

func (c *TCPConn) Read(b []byte) (int, error) {
	if c == nil || c.closed {
		return 0, ErrClosed
	}
	if len(b) == 0 {
		return 0, nil
	}
	for {
		if c.closed {
			return 0, ErrClosed
		}
		n, err := syscall.Read(c.fd, b)
		if err == nil {
			if n == 0 {
				return 0, io.EOF
			}
			return n, nil
		}
		if err == syscall.EINTR {
			continue
		}
		if err == syscall.EAGAIN {
			if zfiber.WaitFD(c.fd, syscall.EPOLLIN) != 0 {
				return 0, ErrClosed
			}
			continue
		}
		return 0, err
	}
}

func (c *TCPConn) Write(b []byte) (int, error) {
	if c == nil || c.closed {
		return 0, ErrClosed
	}
	total := 0
	for total < len(b) {
		if c.closed {
			return total, ErrClosed
		}
		n, err := syscall.Write(c.fd, b[total:])
		if err == nil {
			if n <= 0 {
				return total, io.ErrShortWrite
			}
			total += n
			continue
		}
		if err == syscall.EINTR {
			continue
		}
		if err == syscall.EAGAIN {
			if zfiber.WaitFD(c.fd, syscall.EPOLLOUT) != 0 {
				return total, ErrClosed
			}
			continue
		}
		return total, err
	}
	return total, nil
}

func (c *TCPConn) Close() error {
	if c == nil || c.closed {
		return ErrClosed
	}
	c.closed = true
	zfiber.WakeFD(c.fd)
	return syscall.Close(c.fd)
}

func (c *TCPConn) CloseWrite() error {
	if c == nil || c.closed {
		return ErrClosed
	}
	return syscall.Shutdown(c.fd, syscall.SHUT_WR)
}

func (c *TCPConn) LocalAddr() Addr  { return c.laddr }
func (c *TCPConn) RemoteAddr() Addr { return c.raddr }

type TCPListener struct {
	fd     int
	addr   *TCPAddr
	closed bool
}

func (l *TCPListener) AcceptTCP() (*TCPConn, error) {
	if l == nil || l.closed {
		return nil, ErrClosed
	}
	for {
		if l.closed {
			return nil, ErrClosed
		}
		cfd, rip, rport, err := syscall.AcceptInet4Flags(l.fd, syscall.SOCK_CLOEXEC|syscall.SOCK_NONBLOCK)
		if err == nil {
			lip, lport, _ := syscall.GetsocknameInet4(cfd)
			return &TCPConn{
				fd:    cfd,
				laddr: &TCPAddr{IP: IP{lip[0], lip[1], lip[2], lip[3]}, Port: lport},
				raddr: &TCPAddr{IP: IP{rip[0], rip[1], rip[2], rip[3]}, Port: rport},
			}, nil
		}
		if err == syscall.EINTR || err == syscall.ECONNABORTED {
			zfiber.Yield()
			continue
		}
		if err == syscall.EAGAIN {
			if zfiber.WaitFD(l.fd, syscall.EPOLLIN) != 0 {
				return nil, ErrClosed
			}
			continue
		}
		return nil, err
	}
}

func (l *TCPListener) Accept() (Conn, error) {
	c, err := l.AcceptTCP()
	if err != nil {
		return nil, err
	}
	return c, nil
}

func (l *TCPListener) Close() error {
	if l == nil || l.closed {
		return ErrClosed
	}
	l.closed = true
	zfiber.WakeFD(l.fd)
	_ = syscall.Shutdown(l.fd, syscall.SHUT_RDWR)
	return syscall.Close(l.fd)
}

func (l *TCPListener) Addr() Addr { return l.addr }

func Listen(network, address string) (Listener, error) {
	if network != "tcp" && network != "tcp4" {
		return nil, errors.New("unsupported network: " + network)
	}
	ip, port, err := resolveTCPAddr4(address)
	if err != nil {
		return nil, err
	}
	fd, err := syscall.Socket(syscall.AF_INET, syscall.SOCK_STREAM|syscall.SOCK_CLOEXEC|syscall.SOCK_NONBLOCK, 0)
	if err != nil {
		return nil, err
	}
	_ = syscall.SetsockoptInt(fd, syscall.SOL_SOCKET, syscall.SO_REUSEADDR, 1)
	if err := syscall.BindInet4(fd, ip, port); err != nil {
		_ = syscall.Close(fd)
		return nil, err
	}
	if err := syscall.Listen(fd, 128); err != nil {
		_ = syscall.Close(fd)
		return nil, err
	}
	lip, lport, err := syscall.GetsocknameInet4(fd)
	if err != nil {
		lip = ip
		lport = port
	}
	return &TCPListener{
		fd:   fd,
		addr: &TCPAddr{IP: IP{lip[0], lip[1], lip[2], lip[3]}, Port: lport},
	}, nil
}

func Dial(network, address string) (Conn, error) {
	if network != "tcp" && network != "tcp4" {
		return nil, errors.New("unsupported network: " + network)
	}
	ip, port, err := resolveTCPAddr4(address)
	if err != nil {
		return nil, err
	}
	fd, err := syscall.Socket(syscall.AF_INET, syscall.SOCK_STREAM|syscall.SOCK_CLOEXEC|syscall.SOCK_NONBLOCK, 0)
	if err != nil {
		return nil, err
	}
	if err := syscall.ConnectInet4(fd, ip, port); err != nil {
		if err == syscall.EINPROGRESS || err == syscall.EAGAIN {
			if zfiber.WaitFD(fd, syscall.EPOLLOUT) != 0 {
				_ = syscall.Close(fd)
				return nil, ErrClosed
			}
			soErr, gerr := syscall.GetsockoptInt(fd, syscall.SOL_SOCKET, syscall.SO_ERROR)
			if gerr != nil || soErr != 0 {
				_ = syscall.Close(fd)
				if soErr != 0 {
					return nil, syscall.Errno(soErr)
				}
				return nil, gerr
			}
		} else {
			_ = syscall.Close(fd)
			return nil, err
		}
	}
	lip, lport, _ := syscall.GetsocknameInet4(fd)
	return &TCPConn{
		fd:    fd,
		laddr: &TCPAddr{IP: IP{lip[0], lip[1], lip[2], lip[3]}, Port: lport},
		raddr: &TCPAddr{IP: IP{ip[0], ip[1], ip[2], ip[3]}, Port: port},
	}, nil
}
