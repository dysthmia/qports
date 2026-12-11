package docker

import (
	"context"
	"net"
	"net/http"
	"time"
)

func newDockerClient(socketPath string) *http.Client {
	return &http.Client{
		Transport: &http.Transport{
			DialContext: func(
				ctx context.Context,
				network string,
				addr string,
			) (net.Conn, error) {
				dialer := net.Dialer{}
				return dialer.DialContext(ctx, "unix", socketPath)
			},
		},

		Timeout: 5 * time.Second,
	}
}
