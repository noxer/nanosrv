// Command nanosrv is a tiny static file server that serves a directory over
// HTTP, or HTTPS with HTTP/2 when given a certificate and key.
package main

import (
	"errors"
	"flag"
	"fmt"
	"net/http"
	"os"
	"time"
)

var (
	dir     string
	port    string
	crtFile string
	keyFile string
)

func init() {
	d, err := os.Getwd()
	if err != nil {
		fmt.Printf("Error: %s\n", err)
	}
	flag.StringVar(&dir, "d", d, "The directory that should be served.")
	flag.StringVar(&port, "p", ":8888", "The port/interface the server should work on.")
	flag.StringVar(&crtFile, "c", "", "The certificate file for HTTPS connections.")
	flag.StringVar(&keyFile, "k", "", "The private key file for HTTPS connections.")
	flag.Parse()
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %s\n", err)
		os.Exit(1)
	}
}

func run() error {
	if err := checkConfig(); err != nil {
		return err
	}
	fmt.Printf("Starting nano server...\nServing directory: %s\n", dir)
	srv := newServer()
	if crtFile != "" {
		fmt.Printf("Using certificate: %s\nUsing private key: %s\n", crtFile, keyFile)
		fmt.Printf("Starting HTTPS server on port %s... Kill with [Ctrl]-[C]!\n", port)
		return srv.ListenAndServeTLS(crtFile, keyFile)
	}
	fmt.Println("No certificate and key provided!")
	fmt.Printf("Starting HTTP server on port %s... Kill with [Ctrl]-[C]!\n", port)
	return srv.ListenAndServe()
}

// checkConfig reports flag values the server can't sensibly start with.
func checkConfig() error {
	if (crtFile == "") != (keyFile == "") {
		return errors.New("HTTPS needs both a certificate (-c) and a private key (-k)")
	}
	info, err := os.Stat(dir)
	if err != nil {
		return fmt.Errorf("can't serve directory: %w", err)
	}
	if !info.IsDir() {
		return fmt.Errorf("can't serve %q: not a directory", dir)
	}
	return nil
}

func newServer() *http.Server {
	return &http.Server{
		Addr:              port,
		Handler:           &requestLogger{http.FileServer(http.Dir(dir))},
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       2 * time.Minute,
	}
}

type requestLogger struct {
	h http.Handler
}

func (l *requestLogger) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	fmt.Printf("%q --> %q started\n", r.RemoteAddr, r.URL.Path)
	l.h.ServeHTTP(w, r)
	fmt.Printf("%q --> %q finished\n", r.RemoteAddr, r.URL.Path)
}
