// Pure-Go time package for ZeroGo, backed by Linux clock_gettime & nanosleep (zero libc, zero GC).
package time

import "syscall"

type Duration int64

const (
	Nanosecond  Duration = 1
	Microsecond          = 1000 * Nanosecond
	Millisecond          = 1000 * Microsecond
	Second               = 1000 * Millisecond
	Minute               = 60 * Second
	Hour                 = 60 * Minute
)

func (d Duration) Nanoseconds() int64  { return int64(d) }
func (d Duration) Microseconds() int64 { return int64(d) / 1000 }
func (d Duration) Milliseconds() int64 { return int64(d) / 1000000 }
func (d Duration) Seconds() float64    { return float64(d) / float64(Second) }

type Time struct {
	sec     int64
	nsec    int64
	mono    int64
	hasMono bool
}

func Now() Time {
	sec, nsec, _ := syscall.ClockGettime(syscall.CLOCK_REALTIME)
	msec, mnsec, merr := syscall.ClockGettime(syscall.CLOCK_MONOTONIC)
	if merr == nil {
		return Time{sec: sec, nsec: nsec, mono: msec*1000000000 + mnsec, hasMono: true}
	}
	return Time{sec: sec, nsec: nsec}
}

func Unix(sec int64, nsec int64) Time {
	if nsec < 0 || nsec >= 1000000000 {
		n := nsec / 1000000000
		sec += n
		nsec -= n * 1000000000
		if nsec < 0 {
			nsec += 1000000000
			sec--
		}
	}
	return Time{sec: sec, nsec: nsec}
}

func UnixMilli(msec int64) Time {
	return Unix(msec/1000, (msec%1000)*1000000)
}

func UnixMicro(usec int64) Time {
	return Unix(usec/1000000, (usec%1000000)*1000)
}

func (t Time) Unix() int64      { return t.sec }
func (t Time) UnixNano() int64  { return t.sec*1000000000 + t.nsec }
func (t Time) UnixMilli() int64 { return t.sec*1000 + t.nsec/1000000 }
func (t Time) UnixMicro() int64 { return t.sec*1000000 + t.nsec/1000 }
func (t Time) Nanosecond() int  { return int(t.nsec) }
func (t Time) IsZero() bool     { return t.sec == 0 && t.nsec == 0 }

func (t Time) Add(d Duration) Time {
	ns := t.nsec + int64(d)
	sec := t.sec + ns/1000000000
	ns = ns % 1000000000
	if ns < 0 {
		ns += 1000000000
		sec--
	}
	out := Time{sec: sec, nsec: ns}
	if t.hasMono {
		out.mono = t.mono + int64(d)
		out.hasMono = true
	}
	return out
}

func (t Time) Sub(u Time) Duration {
	if t.hasMono && u.hasMono {
		return Duration(t.mono - u.mono)
	}
	return Duration((t.sec-u.sec)*1000000000 + (t.nsec - u.nsec))
}

func (t Time) Before(u Time) bool {
	if t.hasMono && u.hasMono {
		return t.mono < u.mono
	}
	return t.sec < u.sec || (t.sec == u.sec && t.nsec < u.nsec)
}

func (t Time) After(u Time) bool {
	return u.Before(t)
}

func (t Time) Equal(u Time) bool {
	if t.hasMono && u.hasMono {
		return t.mono == u.mono
	}
	return t.sec == u.sec && t.nsec == u.nsec
}

func Since(t Time) Duration {
	return Now().Sub(t)
}

func Until(t Time) Duration {
	return t.Sub(Now())
}

func Sleep(d Duration) {
	if d <= 0 {
		return
	}
	sec := int64(d) / 1000000000
	nsec := int64(d) % 1000000000
	_ = syscall.Nanosleep(sec, nsec)
}
