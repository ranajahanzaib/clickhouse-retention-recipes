package clickhouse

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

type Client struct {
	URL, User, Password string
	HTTP                *http.Client
}

func FromEnv() *Client {
	u := os.Getenv("CLICKHOUSE_URL")
	if u == "" {
		u = "http://localhost:8123"
	}
	return &Client{u, os.Getenv("CLICKHOUSE_USER"), os.Getenv("CLICKHOUSE_PASSWORD"), &http.Client{Timeout: 30 * time.Second}}
}
func (c *Client) Query(ctx context.Context, q string) (string, error) {
	u, e := url.Parse(c.URL)
	if e != nil || (u.Scheme != "http" && u.Scheme != "https") || u.User != nil {
		return "", fmt.Errorf("invalid ClickHouse URL")
	}
	req, e := http.NewRequestWithContext(ctx, "POST", u.String(), strings.NewReader(q))
	if e != nil {
		return "", fmt.Errorf("invalid request")
	}
	if c.User != "" {
		req.SetBasicAuth(c.User, c.Password)
	}
	res, e := c.HTTP.Do(req)
	if e != nil {
		return "", fmt.Errorf("ClickHouse connection failed")
	}
	defer res.Body.Close()
	b, e := io.ReadAll(io.LimitReader(res.Body, 8<<20))
	if e != nil {
		return "", e
	}
	if res.StatusCode != 200 {
		return "", fmt.Errorf("ClickHouse returned HTTP %d", res.StatusCode)
	}
	return strings.TrimSpace(string(b)), nil
}
