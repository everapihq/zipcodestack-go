package zipcodestack

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const defaultBaseURL = "https://api.zipcodestack.com/v1"

// Client is a Zipcodestack API client.
type Client struct {
	APIKey      string
	BaseURL     string
	AuthInQuery bool
	HTTP        *http.Client
}

// New creates a new client with defaults.
func New(apiKey string) *Client {
	if strings.TrimSpace(apiKey) == "" {
		panic("zipcodestack: apiKey must be non-empty")
	}
	return &Client{
		APIKey:      apiKey,
		BaseURL:     defaultBaseURL,
		AuthInQuery: false,
		HTTP:        &http.Client{Timeout: 30 * time.Second},
	}
}

// SetAuthInQuery toggles query parameter authentication.
func (c *Client) SetAuthInQuery(v bool) { c.AuthInQuery = v }

func (c *Client) get(ctx context.Context, path string, params map[string]any, out any) error {
	base := strings.TrimRight(c.BaseURL, "/")
	p := strings.TrimLeft(path, "/")
	u, err := url.Parse(base + "/" + p)
	if err != nil {
		return err
	}

	q := u.Query()
	if c.AuthInQuery {
		q.Set("apikey", c.APIKey)
	}
	for k, v := range params {
		if v == nil {
			continue
		}
		switch vv := v.(type) {
		case string:
			if vv != "" {
				q.Set(k, vv)
			}
		case fmt.Stringer:
			q.Set(k, vv.String())
		default:
			b, _ := json.Marshal(v)
			q.Set(k, string(b))
		}
	}
	u.RawQuery = q.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	if !c.AuthInQuery {
		req.Header.Set("apikey", c.APIKey)
	}

	resp, err := c.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("zipcodestack: %d %s: %s", resp.StatusCode, resp.Status, string(body))
	}
	if out == nil {
		return nil
	}
	return json.Unmarshal(body, out)
}

// Status returns API status and quota information.
func (c *Client) Status() (map[string]any, error) {
	var out map[string]any
	err := c.get(context.Background(), "status", nil, &out)
	return out, err
}

// Search queries zip/postal code information.
// Example params: {"postal_code": "10001", "country": "US"}
func (c *Client) Search(params map[string]any) (map[string]any, error) {
	var out map[string]any
	err := c.get(context.Background(), "search", params, &out)
	return out, err
}

// Distance calculates the distance between two zip/postal codes.
// Example params: {"from": "10001", "to": "94105", "unit": "mi"}
func (c *Client) Distance(params map[string]any) (map[string]any, error) {
	var out map[string]any
	err := c.get(context.Background(), "distance", params, &out)
	return out, err
}
