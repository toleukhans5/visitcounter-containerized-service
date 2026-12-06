// visitcounter — шағын HTTP-сервис: Redis-те кіру санағышын сақтайды.
// Тек стандартты кітапхана қолданылады (сыртқы тәуелділік жоқ → SBOM шағын, осалдық беті аз).
package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

// ---------- Redis (RESP) минималды клиент ----------

type redisClient struct {
	addr     string
	password string
	timeout  time.Duration
}

func (c *redisClient) do(args ...string) (string, error) {
	conn, err := net.DialTimeout("tcp", c.addr, c.timeout)
	if err != nil {
		return "", err
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(c.timeout))
	r := bufio.NewReader(conn)
	if c.password != "" {
		if _, err := roundTrip(conn, r, "AUTH", c.password); err != nil {
			return "", err
		}
	}
	return roundTrip(conn, r, args...)
}

func roundTrip(conn net.Conn, r *bufio.Reader, args ...string) (string, error) {
	var b strings.Builder
	fmt.Fprintf(&b, "*%d\r\n", len(args))
	for _, a := range args {
		fmt.Fprintf(&b, "$%d\r\n%s\r\n", len(a), a)
	}
	if _, err := conn.Write([]byte(b.String())); err != nil {
		return "", err
	}
	line, err := r.ReadString('\n')
	if err != nil {
		return "", err
	}
	line = strings.TrimRight(line, "\r\n")
	if line == "" {
		return "", errors.New("empty redis reply")
	}
	switch line[0] {
	case '+', ':':
		return line[1:], nil
	case '-':
		return "", errors.New("redis: " + line[1:])
	default:
		return "", errors.New("unexpected redis reply")
	}
}

// ---------- Метрикалар (Prometheus мәтіндік форматы) ----------

var buckets = []float64{0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5}

type metrics struct {
	mu       sync.Mutex
	requests map[string]uint64 // "path|status" -> саны
	hist     map[string][]uint64
	histSum  map[string]float64
	histCnt  map[string]uint64
	inflight atomic.Int64
	redisErr atomic.Uint64
}

func newMetrics() *metrics {
	return &metrics{requests: map[string]uint64{}, hist: map[string][]uint64{},
		histSum: map[string]float64{}, histCnt: map[string]uint64{}}
}

func (m *metrics) observe(path string, status int, d time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.requests[path+"|"+strconv.Itoa(status)]++
	h, ok := m.hist[path]
	if !ok {
		h = make([]uint64, len(buckets))
		m.hist[path] = h
	}
	s := d.Seconds()
	for i, le := range buckets {
		if s <= le {
			h[i]++
		}
	}
	m.histSum[path] += s
	m.histCnt[path]++
}

func (m *metrics) render(w http.ResponseWriter) {
	m.mu.Lock()
	defer m.mu.Unlock()
	w.Header().Set("Content-Type", "text/plain; version=0.0.4")
	fmt.Fprintln(w, "# HELP http_requests_total HTTP сұраныстар саны.")
	fmt.Fprintln(w, "# TYPE http_requests_total counter")
	for k, v := range m.requests {
		p := strings.SplitN(k, "|", 2)
		fmt.Fprintf(w, "http_requests_total{path=%q,status=%q} %d\n", p[0], p[1], v)
	}
	fmt.Fprintln(w, "# HELP http_request_duration_seconds Сұранысты өңдеу ұзақтығы.")
	fmt.Fprintln(w, "# TYPE http_request_duration_seconds histogram")
	for p, h := range m.hist {
		for i, le := range buckets {
			fmt.Fprintf(w, "http_request_duration_seconds_bucket{path=%q,le=\"%g\"} %d\n", p, le, h[i])
		}
		fmt.Fprintf(w, "http_request_duration_seconds_bucket{path=%q,le=\"+Inf\"} %d\n", p, m.histCnt[p])
		fmt.Fprintf(w, "http_request_duration_seconds_sum{path=%q} %g\n", p, m.histSum[p])
		fmt.Fprintf(w, "http_request_duration_seconds_count{path=%q} %d\n", p, m.histCnt[p])
	}
	fmt.Fprintln(w, "# HELP http_requests_in_flight Қазір өңделіп жатқан сұраныстар.")
	fmt.Fprintln(w, "# TYPE http_requests_in_flight gauge")
	fmt.Fprintf(w, "http_requests_in_flight %d\n", m.inflight.Load())
	fmt.Fprintln(w, "# HELP redis_errors_total Redis-ке қатынас қателері.")
	fmt.Fprintln(w, "# TYPE redis_errors_total counter")
	fmt.Fprintf(w, "redis_errors_total %d\n", m.redisErr.Load())
}

// ---------- HTTP ----------

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (s *statusWriter) WriteHeader(c int) { s.status = c; s.ResponseWriter.WriteHeader(c) }

type server struct {
	rdb *redisClient
	m   *metrics
}

// instrument — белгілер кардиналдығын шектеу үшін тек белгілі жолдарды атайды.
func (s *server) instrument(path string, h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s.m.inflight.Add(1)
		defer s.m.inflight.Add(-1)
		start := time.Now()
		sw := &statusWriter{ResponseWriter: w, status: 200}
		h(sw, r)
		s.m.observe(path, sw.status, time.Since(start))
	}
}

func (s *server) hits(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	v, err := s.rdb.do("INCR", "hits")
	if err != nil {
		s.m.redisErr.Add(1)
		slog.Error("redis incr failed", "err", err)
		http.Error(w, `{"error":"storage unavailable"}`, http.StatusServiceUnavailable)
		return
	}
	host, _ := os.Hostname()
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{"hits": v, "served_by": host})
}

func (s *server) ready(w http.ResponseWriter, _ *http.Request) {
	if _, err := s.rdb.do("PING"); err != nil {
		s.m.redisErr.Add(1)
		http.Error(w, "redis not ready", http.StatusServiceUnavailable)
		return
	}
	fmt.Fprintln(w, "ready")
}

func (s *server) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", s.instrument("/", s.hits))
	mux.HandleFunc("/healthz", s.instrument("/healthz", func(w http.ResponseWriter, _ *http.Request) { fmt.Fprintln(w, "ok") }))
	mux.HandleFunc("/readyz", s.instrument("/readyz", s.ready))
	mux.HandleFunc("/metrics", func(w http.ResponseWriter, _ *http.Request) { s.m.render(w) })
	return mux
}

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func main() {
	// `visitcounter healthcheck` — distroless-та curl/shell жоқ, сондықтан HEALTHCHECK өзін-өзі тексереді.
	if len(os.Args) > 1 && os.Args[1] == "healthcheck" {
		c := http.Client{Timeout: 2 * time.Second}
		resp, err := c.Get("http://127.0.0.1:8080/healthz")
		if err != nil || resp.StatusCode != 200 {
			os.Exit(1)
		}
		os.Exit(0)
	}
	// Құпия — файлдан оқылады (Compose secrets / Kubernetes Secret томы), env арқылы емес.
	pass := ""
	if f := os.Getenv("REDIS_PASSWORD_FILE"); f != "" {
		b, err := os.ReadFile(f)
		if err != nil {
			slog.Error("cannot read secret file", "err", err)
			os.Exit(1)
		}
		pass = strings.TrimSpace(string(b))
	}
	srv := &server{
		rdb: &redisClient{addr: env("REDIS_ADDR", "cache:6379"), password: pass, timeout: 2 * time.Second},
		m:   newMetrics(),
	}
	hs := &http.Server{Addr: env("LISTEN_ADDR", ":8080"), Handler: srv.routes(),
		ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 10 * time.Second}

	go func() {
		slog.Info("listening", "addr", hs.Addr)
		if err := hs.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("server failed", "err", err)
			os.Exit(1)
		}
	}()
	// Graceful shutdown: SIGTERM → Kubernetes/Docker подты дұрыс тоқтатады.
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGTERM, syscall.SIGINT)
	<-stop
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = hs.Shutdown(ctx)
}
