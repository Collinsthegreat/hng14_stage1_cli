package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/Collinsthegreat/hng14_stage1_cli/internal/auth"
)

// Client is a thin HTTP client that:
//   - Adds Authorization: Bearer <access_token> to every request
//   - Adds X-API-Version: 1 to every request
//   - On 401, transparently refreshes tokens and retries once
type Client struct {
	backendURL string
	creds      *auth.Credentials
	http       *http.Client
}

// New creates a new API client. creds may be nil for unauthenticated requests.
func New(backendURL string, creds *auth.Credentials) *Client {
	return &Client{
		backendURL: strings.TrimRight(backendURL, "/"),
		creds:      creds,
		http:       &http.Client{Timeout: 30 * time.Second},
	}
}

// Get performs an authenticated GET to path (relative, e.g. "/api/profiles").
func (c *Client) Get(path string) ([]byte, int, error) {
	return c.do("GET", path, nil, true)
}

// Post performs an authenticated POST to path with a JSON body.
func (c *Client) Post(path string, body any) ([]byte, int, error) {
	b, err := json.Marshal(body)
	if err != nil {
		return nil, 0, err
	}
	return c.do("POST", path, b, true)
}

// Delete performs an authenticated DELETE to path.
func (c *Client) Delete(path string) ([]byte, int, error) {
	return c.do("DELETE", path, nil, true)
}

// PostPublic sends an unauthenticated POST (used for /auth/logout, /auth/refresh).
func (c *Client) PostPublic(path string, body any) ([]byte, int, error) {
	b, _ := json.Marshal(body)
	return c.do("POST", path, b, false)
}

// ─── internals ────────────────────────────────────────────────────────────────

func (c *Client) do(method, path string, bodyData []byte, withAuth bool) ([]byte, int, error) {
	var bodyReader io.Reader
	if bodyData != nil {
		bodyReader = bytes.NewReader(bodyData)
	}

	resp, err := c.request(method, path, bodyReader, withAuth)
	if err != nil {
		return nil, 0, err
	}
	data, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	if err != nil {
		return nil, 0, err
	}

	// If 401 and we have a refresh token, try refresh once then retry
	if resp.StatusCode == http.StatusUnauthorized && withAuth && c.creds != nil && c.creds.RefreshToken != "" {
		if refreshErr := c.refreshTokens(); refreshErr == nil {
			// Rebuild body reader for retry
			if bodyData != nil {
				bodyReader = bytes.NewReader(bodyData)
			} else {
				bodyReader = nil
			}
			resp2, err2 := c.request(method, path, bodyReader, withAuth)
			if err2 != nil {
				return nil, 0, err2
			}
			data2, err2 := io.ReadAll(resp2.Body)
			resp2.Body.Close()
			if err2 != nil {
				return nil, 0, err2
			}
			return data2, resp2.StatusCode, nil
		}
	}

	return data, resp.StatusCode, nil
}

func (c *Client) request(method, path string, body io.Reader, withAuth bool) (*http.Response, error) {
	req, err := http.NewRequest(method, c.backendURL+path, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-API-Version", "1")
	if withAuth && c.creds != nil {
		req.Header.Set("Authorization", "Bearer "+c.creds.AccessToken)
	}
	return c.http.Do(req)
}

func (c *Client) refreshTokens() error {
	type refreshReq struct {
		RefreshToken string `json:"refresh_token"`
	}
	type refreshResp struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
	}

	b, _ := json.Marshal(refreshReq{RefreshToken: c.creds.RefreshToken})
	req, err := http.NewRequest("POST", c.backendURL+"/auth/refresh", bytes.NewReader(b))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("refresh failed: %d", resp.StatusCode)
	}

	var rr refreshResp
	if err := json.NewDecoder(resp.Body).Decode(&rr); err != nil {
		return err
	}

	c.creds.AccessToken = rr.AccessToken
	c.creds.RefreshToken = rr.RefreshToken
	return auth.Save(c.creds)
}
