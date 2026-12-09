package main

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net"
	"slices"
	"strings"
	"sync"

	"golang.org/x/sync/errgroup"
)

func handleConn(ctx context.Context, conn net.Conn) error {
	defer conn.Close()
	r := bufio.NewReader(conn)
	for {
		select {
		case <-ctx.Done():
			return nil
		default:
		}
		line, err := r.ReadString('\n')
		if len(line) > 0 {
			reply := "echo:" + strings.TrimRight(line, "\r\n") + "\n"
			if _, werr := io.WriteString(conn, reply); werr != nil {
				return werr
			}
		}
		if err != nil {
			if err == io.EOF {
				return nil
			}
			return err
		}
	}
}

func runServer(ctx context.Context, ln net.Listener) error {
	g, gctx := errgroup.WithContext(ctx)
	g.SetLimit(8)

	// Graceful shutdown: closing the listener unblocks Accept when ctx is cancelled.
	go func() {
		<-gctx.Done()
		_ = ln.Close()
	}()

	for {
		conn, err := ln.Accept()
		if err != nil {
			select {
			case <-gctx.Done():
				return g.Wait()
			default:
				return err
			}
		}
		c := conn
		g.Go(func() error {
			return handleConn(gctx, c)
		})
	}
}

func runClient(addr string, id int, payload string) (string, error) {
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		return "", err
	}
	defer conn.Close()

	if _, err := io.WriteString(conn, payload+"\n"); err != nil {
		return "", err
	}
	r := bufio.NewReader(conn)
	resp, err := r.ReadString('\n')
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("client-%d:%s", id, strings.TrimRight(resp, "\r\n")), nil
}

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		fmt.Println("listen err:", err)
		return
	}
	addr := ln.Addr().String()

	srvErr := make(chan error, 1)
	go func() {
		srvErr <- runServer(ctx, ln)
	}()

	inputs := []string{"alpha", "beta", "gamma", "delta"}
	results := make(chan string, len(inputs))

	var mu sync.Mutex
	var completed int
	var wg sync.WaitGroup

	for i, msg := range inputs {
		wg.Add(1)
		id := i
		payload := msg
		go func() {
			defer wg.Done()
			res, cerr := runClient(addr, id, payload)
			if cerr != nil {
				results <- fmt.Sprintf("client-%d:ERR:%s", id, cerr.Error())
				return
			}
			mu.Lock()
			completed++
			mu.Unlock()
			results <- res
		}()
	}

	wg.Wait()
	close(results)

	var lines []string
	for line := range results {
		lines = append(lines, line)
	}
	slices.Sort(lines)

	cancel()
	serr := <-srvErr

	fmt.Println("completed:", completed)
	for _, l := range lines {
		fmt.Println(l)
	}
	fmt.Println("shutdown_ok:", serr == nil)
}
