package main

import (
	"bufio"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// fakeRedis — INCR/PING/AUTH жауап беретін шағын сервер (тесті Redis-сіз өткізу үшін).
func fakeRedis(t *testing.T, password string) string {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	n := 0
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go func(c net.Conn) {
				defer c.Close()
				r := bufio.NewReader(c)
				authed := password == ""
				for {
					l, err := r.ReadString('\n')
					if err != nil {
						return
					}
					cnt := 0
					if _, e := fmtSscan(l[1:], &cnt); e != nil {
						return
					}
					var args []string
					for i := 0; i < cnt; i++ {
						r.ReadString('\n')
						a, _ := r.ReadString('\n')
						args = append(args, strings.TrimSpace(a))
					}
					switch strings.ToUpper(args[0]) {
					case "AUTH":
						if args[1] == password {
							authed = true
							c.Write([]byte("+OK\r\n"))
						} else {
							c.Write([]byte("-ERR invalid password\r\n"))
						}
					case "PING":
						if !authed {
							c.Write([]byte("-NOAUTH\r\n"))
						} else {
							c.Write([]byte("+PONG\r\n"))
						}
					case "INCR":
						if !authed {
							c.Write([]byte("-NOAUTH\r\n"))
						} else {
							n++
							c.Write([]byte(":" + itoa(n) + "\r\n"))
						}
					}
				}
			}(c)
		}
	}()
	return ln.Addr().String()
}

func TestHitsAndMetrics(t *testing.T) {
	addr := fakeRedis(t, "s3cret")
	s := &server{rdb: &redisClient{addr: addr, password: "s3cret", timeout: time.Second}, m: newMetrics()}
	ts := httptest.NewServer(s.routes())
	defer ts.Close()

	for i := 1; i <= 2; i++ {
		resp, err := http.Get(ts.URL + "/")
		if err != nil || resp.StatusCode != 200 {
			t.Fatalf("GET / failed: %v %v", err, resp)
		}
	}
	if resp, _ := http.Get(ts.URL + "/readyz"); resp.StatusCode != 200 {
		t.Fatalf("readyz = %d", resp.StatusCode)
	}
	resp, _ := http.Get(ts.URL + "/metrics")
	buf := new(strings.Builder)
	sc := bufio.NewScanner(resp.Body)
	for sc.Scan() {
		buf.WriteString(sc.Text() + "\n")
	}
	if !strings.Contains(buf.String(), `http_requests_total{path="/",status="200"} 2`) {
		t.Fatalf("metrics missing counter:\n%s", buf)
	}
}

func TestRedisDownGives503(t *testing.T) {
	s := &server{rdb: &redisClient{addr: "127.0.0.1:1", timeout: 200 * time.Millisecond}, m: newMetrics()}
	ts := httptest.NewServer(s.routes())
	defer ts.Close()
	if resp, _ := http.Get(ts.URL + "/readyz"); resp.StatusCode != 503 {
		t.Fatalf("readyz = %d, want 503", resp.StatusCode)
	}
	if s.m.redisErr.Load() == 0 {
		t.Fatal("redis error counter not incremented")
	}
}
