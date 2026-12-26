package main

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"hash/fnv"
	"io"
	"net"
	"net/http"
	"os"
	"sort"
	"sync"
	"time"
)

type jsonMsg struct {
	Message string `json:"message"`
	ID      int    `json:"id"`
}

func newHandler() http.Handler {
	mux := http.NewServeMux()
	plainBody := []byte("Hello, World!")
	mux.HandleFunc("/plaintext", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		w.Header().Set("Content-Length", "13")
		_, _ = w.Write(plainBody)
	})
	mux.HandleFunc("/json", func(w http.ResponseWriter, _ *http.Request) {
		raw, err := json.Marshal(jsonMsg{Message: "Hello, World!", ID: 42})
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Content-Length", fmt.Sprintf("%d", len(raw)))
		_, _ = w.Write(raw)
	})
	return mux
}

type loadStats struct {
	checksum  string
	totalReqs int
	elapsed   time.Duration
	qps       float64
	p50US     int64
	p99US     int64
}

func runLoad(client *http.Client, baseURL, path string, expected []byte, workers, reqsPerWorker int) loadStats {
	url := baseURL + path
	// Warmup probe guarantees server accept loop is active before load starts.
	if resp, err := client.Get(url); err != nil {
		panic("warmup " + err.Error())
	} else {
		_, _ = io.Copy(io.Discard, resp.Body)
		_ = resp.Body.Close()
	}

	total := workers * reqsPerWorker
	latencies := make([][]int64, workers)
	for w := range latencies {
		latencies[w] = make([]int64, reqsPerWorker)
	}

	var wg sync.WaitGroup
	wg.Add(workers)

	start := time.Now()
	for w := 0; w < workers; w++ {
		go func(wid int) {
			defer wg.Done()
			lats := latencies[wid]
			for i := 0; i < reqsPerWorker; i++ {
				t0 := time.Now()
				var resp *http.Response
				var err error
				for attempt := 0; attempt < 2; attempt++ {
					resp, err = client.Get(url)
					if err == nil {
						break
					}
				}
				if err != nil {
					panic("get " + err.Error())
				}
				body, err := io.ReadAll(resp.Body)
				_ = resp.Body.Close()
				if err != nil {
					panic("read " + err.Error())
				}
				if resp.StatusCode != http.StatusOK {
					panic(fmt.Sprintf("unexpected status %d", resp.StatusCode))
				}
				if !bytes.Equal(bytes.TrimSpace(body), expected) {
					panic(fmt.Sprintf("unexpected body %q != %q", string(body), string(expected)))
				}
				lats[i] = time.Since(t0).Microseconds()
			}
		}(w)
	}
	wg.Wait()
	elapsed := time.Since(start)

	all := make([]int64, 0, total)
	for _, lats := range latencies {
		all = append(all, lats...)
	}
	sort.Slice(all, func(i, j int) bool { return all[i] < all[j] })

	h := fnv.New64a()
	_, _ = h.Write(expected)
	_, _ = fmt.Fprintf(h, ":%d", total)

	p50 := all[len(all)*50/100]
	p99 := all[len(all)*99/100]
	qps := float64(total) / elapsed.Seconds()

	return loadStats{
		checksum:  fmt.Sprintf("%016x", h.Sum64()),
		totalReqs: total,
		elapsed:   elapsed,
		qps:       qps,
		p50US:     p50,
		p99US:     p99,
	}
}

func main() {
	serveAddr := flag.String("serve", "", "optional address (e.g. :8080) to run standalone server for wrk/oha")
	flag.Parse()

	if *serveAddr != "" {
		srv := &http.Server{Addr: *serveAddr, Handler: newHandler()}
		fmt.Printf("listening on %s\n", *serveAddr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			panic(err)
		}
		return
	}

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		panic(err)
	}
	srv := &http.Server{Handler: newHandler()}
	go func() {
		_ = srv.Serve(ln)
	}()
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = srv.Shutdown(ctx)
	}()

	workers := 16
	reqsPerWorker := 400
	if os.Getenv("BENCH_QUICK") == "1" {
		workers = 8
		reqsPerWorker = 150
	}

	transport := &http.Transport{
		MaxIdleConns:        workers,
		MaxIdleConnsPerHost: workers,
		MaxConnsPerHost:     workers,
		DisableCompression:  true,
	}
	client := &http.Client{Transport: transport, Timeout: 10 * time.Second}
	defer transport.CloseIdleConnections()

	baseURL := "http://" + ln.Addr().String()
	plain := runLoad(client, baseURL, "/plaintext", []byte("Hello, World!"), workers, reqsPerWorker)
	fmt.Printf("RESULT http_plaintext checksum=%s ops=%d elapsed_ns=%d qps=%.0f p50_us=%d p99_us=%d\n",
		plain.checksum, plain.totalReqs, plain.elapsed.Nanoseconds(), plain.qps, plain.p50US, plain.p99US)

	js := runLoad(client, baseURL, "/json", []byte(`{"message":"Hello, World!","id":42}`), workers, reqsPerWorker)
	fmt.Printf("RESULT http_json checksum=%s ops=%d elapsed_ns=%d qps=%.0f p50_us=%d p99_us=%d\n",
		js.checksum, js.totalReqs, js.elapsed.Nanoseconds(), js.qps, js.p50US, js.p99US)

	fmt.Printf("CHECKSUM %s_%s\n", plain.checksum, js.checksum)
}
