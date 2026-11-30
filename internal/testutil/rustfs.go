package testutil

import (
	"context"
	"fmt"
	"net/http"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

const (
	// DefaultRustFSImage is the pinned RustFS container image used in tests.
	DefaultRustFSImage = "rustfs/rustfs:1.0.6"

	rustfsAPIPort   = "9000/tcp"
	rustfsAccessKey = "rustfsadmin"
	rustfsSecretKey = "rustfsadmin"
)

// RustFSContainer wraps a running RustFS testcontainer along with its S3 credentials.
type RustFSContainer struct {
	*testcontainers.DockerContainer
	AccessKey string
	SecretKey string
}

// RunRustFS starts a RustFS container and waits until its health endpoint responds OK.
func RunRustFS(ctx context.Context) (*RustFSContainer, error) {
	container, err := testcontainers.Run(
		ctx,
		DefaultRustFSImage,
		testcontainers.WithExposedPorts(rustfsAPIPort),
		testcontainers.WithEnv(map[string]string{
			"RUSTFS_ACCESS_KEY":     rustfsAccessKey,
			"RUSTFS_SECRET_KEY":     rustfsSecretKey,
			"RUSTFS_CONSOLE_ENABLE": "false",
		}),
		testcontainers.WithWaitStrategy(
			wait.ForHTTP("/health").
				WithPort(rustfsAPIPort).
				WithStatusCodeMatcher(func(status int) bool {
					return status == http.StatusOK
				}),
		),
	)
	if err != nil {
		return nil, fmt.Errorf("start rustfs container: %w", err)
	}

	return &RustFSContainer{
		DockerContainer: container,
		AccessKey:       rustfsAccessKey,
		SecretKey:       rustfsSecretKey,
	}, nil
}

// Endpoint returns the HTTP base endpoint (http://host:port) for the RustFS S3 API.
func (rc *RustFSContainer) Endpoint(ctx context.Context) (string, error) {
	endpoint, err := rc.PortEndpoint(ctx, rustfsAPIPort, "http")
	if err != nil {
		return "", fmt.Errorf("resolve rustfs endpoint: %w", err)
	}

	return endpoint, nil
}
