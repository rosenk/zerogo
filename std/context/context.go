// Pure-Go context package for ZeroGo (Go 1.27.5 API, zero-GC compatible).
package context

import (
	"errors"
	"sync"
	"time"
)

var (
	Canceled         = errors.New("context canceled")
	DeadlineExceeded = errors.New("context deadline exceeded")
)

type Context interface {
	Deadline() (deadline time.Time, ok bool)
	Done() <-chan struct{}
	Err() error
	Value(key any) any
}

type CancelFunc func()
type CancelCauseFunc func(cause error)

type emptyCtx struct{}

func (emptyCtx) Deadline() (time.Time, bool) { return time.Time{}, false }
func (emptyCtx) Done() <-chan struct{}       { return nil }
func (emptyCtx) Err() error                  { return nil }
func (emptyCtx) Value(key any) any           { return nil }

var (
	background = new(emptyCtx)
	todo       = new(emptyCtx)
)

func Background() Context { return background }
func TODO() Context       { return todo }

type cancelCtx struct {
	parent   Context
	mu       sync.Mutex
	done     chan struct{}
	err      error
	cause    error
	children []*cancelCtx
}

func (c *cancelCtx) Deadline() (time.Time, bool) {
	if c.parent != nil {
		return c.parent.Deadline()
	}
	return time.Time{}, false
}

func (c *cancelCtx) Done() <-chan struct{} {
	c.mu.Lock()
	if c.done == nil {
		c.done = make(chan struct{})
	}
	d := c.done
	c.mu.Unlock()
	return d
}

func (c *cancelCtx) Err() error {
	c.mu.Lock()
	err := c.err
	c.mu.Unlock()
	return err
}

func (c *cancelCtx) Value(key any) any {
	if c.parent != nil {
		return c.parent.Value(key)
	}
	return nil
}

func (c *cancelCtx) cancel(err, cause error) {
	if err == nil {
		panic("context: internal error: missing cancel error")
	}
	if cause == nil {
		cause = err
	}
	c.mu.Lock()
	if c.err != nil {
		c.mu.Unlock()
		return
	}
	c.err = err
	c.cause = cause
	if c.done == nil {
		c.done = make(chan struct{})
	}
	close(c.done)
	kids := c.children
	c.children = nil
	c.mu.Unlock()
	for _, child := range kids {
		child.cancel(err, cause)
	}
}

func WithCancel(parent Context) (Context, CancelFunc) {
	ctx, cancel := WithCancelCause(parent)
	return ctx, func() { cancel(Canceled) }
}

func WithCancelCause(parent Context) (Context, CancelCauseFunc) {
	if parent == nil {
		panic("cannot create context from nil parent")
	}
	c := &cancelCtx{
		parent: parent,
		done:   make(chan struct{}),
	}
	if pd := parent.Done(); pd != nil {
		if pc, ok := parent.(*cancelCtx); ok {
			pc.mu.Lock()
			if pc.err != nil {
				err := pc.err
				cause := pc.cause
				pc.mu.Unlock()
				c.cancel(err, cause)
			} else {
				pc.children = append(pc.children, c)
				pc.mu.Unlock()
			}
		} else {
			go func() {
				select {
				case <-pd:
					c.cancel(parent.Err(), Cause(parent))
				case <-c.Done():
				}
			}()
		}
	}
	return c, func(cause error) {
		if cause == nil {
			cause = Canceled
		}
		c.cancel(Canceled, cause)
	}
}

func Cause(c Context) error {
	if c == nil {
		return nil
	}
	if cc, ok := c.(*cancelCtx); ok {
		cc.mu.Lock()
		cause := cc.cause
		cc.mu.Unlock()
		return cause
	}
	return c.Err()
}

type valueCtx struct {
	parent Context
	key    any
	val    any
}

func (v *valueCtx) Deadline() (time.Time, bool) { return v.parent.Deadline() }
func (v *valueCtx) Done() <-chan struct{}       { return v.parent.Done() }
func (v *valueCtx) Err() error                  { return v.parent.Err() }
func (v *valueCtx) Value(key any) any {
	if v.key == key {
		return v.val
	}
	return v.parent.Value(key)
}

func WithValue(parent Context, key, val any) Context {
	if parent == nil {
		panic("cannot create context from nil parent")
	}
	return &valueCtx{parent: parent, key: key, val: val}
}
