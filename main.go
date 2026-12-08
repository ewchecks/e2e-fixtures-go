// Command e2e-fixtures-go is a DELIBERATELY VULNERABLE test fixture for exploit-remediate's end-to-end tests.
// Its dependencies are pinned to versions with known, exploited vulnerabilities. Do not use it for anything.
package main

import (
	"bytes"
	"fmt"
	"io"
	"net/http"

	"github.com/andybalholm/brotli"
	"golang.org/x/crypto/ssh"
	"golang.org/x/net/http2"
)

// Server returns an HTTP/2-enabled server (golang.org/x/net/http2).
func Server(addr string) (*http.Server, error) {
	srv := &http.Server{
		Addr: addr,
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprint(w, "ok")
		}),
	}
	if err := http2.ConfigureServer(srv, &http2.Server{}); err != nil {
		return nil, err
	}
	return srv, nil
}

// SSHClientConfig returns an SSH client configuration (golang.org/x/crypto/ssh).
func SSHClientConfig(user string) *ssh.ClientConfig {
	return &ssh.ClientConfig{User: user}
}

// RoundTrip compresses and decompresses data with brotli (github.com/andybalholm/brotli).
func RoundTrip(data []byte) ([]byte, error) {
	var buf bytes.Buffer
	w := brotli.NewWriter(&buf)
	if _, err := w.Write(data); err != nil {
		return nil, err
	}
	if err := w.Close(); err != nil {
		return nil, err
	}
	return io.ReadAll(brotli.NewReader(&buf))
}

func main() {
	out, err := RoundTrip([]byte("exploit-remediate fixture"))
	if err != nil {
		panic(err)
	}
	fmt.Println(string(out), SSHClientConfig("e2e").User)
}
