package api

import (
	"config_manager/pkg/config"
	"net/http"
	"sync"
	"time"
)

type Client struct {
	httpClient *http.Client
	token      string
	spaceID    string
}

var (
	client *Client
	mu     sync.RWMutex
)

// GetClient returns a configured API client (singleton with config sync)
func GetClient() *Client {
	mu.Lock()
	defer mu.Unlock()

	cfg := config.Get()

	// Create new client if doesn't exist or config changed
	if client == nil || client.token != cfg.Token || client.spaceID != cfg.SpaceID {
		client = &Client{
			httpClient: &http.Client{
				Timeout: 30 * time.Second,
				Transport: &http.Transport{
					MaxIdleConns:        100,
					MaxIdleConnsPerHost: 10,
				},
			},
			token:   cfg.Token,
			spaceID: cfg.SpaceID,
		}
	}

	return client
}

func (c *Client) ListUsers() error {
	// Implementation using c.token and c.spaceID
	return nil
}

func (c *Client) CreateUser(name string) error {
	// Implementation using c.token and c.spaceID
	return nil
}
