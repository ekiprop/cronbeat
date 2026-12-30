package main

import (
	"fmt"
	"net"
	"net/http"
	"os"
	"time"
)

// healthCmd is the container's health check: the image has no shell or wget, so the binary checks itself.
// It asks the running server's /healthz on this machine and exits 0 when it answers "ok".
func healthCmd() int {
	url := "http://" + localAddr(envOr("CRONBEAT_ADDR", ":8080")) + "/healthz"
	c := &http.Client{Timeout: 3 * time.Second}
	res, err := c.Get(url)
	if err != nil {
		fmt.Fprintln(os.Stderr, "unhealthy:", err)
		return 1
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		fmt.Fprintln(os.Stderr, "unhealthy: HTTP", res.StatusCode)
		return 1
	}
	return 0
}

// localAddr turns a listen address (":8080", "0.0.0.0:8080", "[::]:8080") into one to call on this machine.
func localAddr(listen string) string {
	host, port, err := net.SplitHostPort(listen)
	if err != nil {
		return listen
	}
	if host == "" || host == "0.0.0.0" || host == "::" {
		host = "127.0.0.1"
	}
	return net.JoinHostPort(host, port)
}
