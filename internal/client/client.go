package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore"
	"github.com/Azure/azure-sdk-for-go/sdk/azcore/policy"
	"github.com/rakeshavasarala/az9s/internal/auth"
)

type Options struct {
	Endpoint string
	TenantID string
	ReadOnly bool
	Logger   *slog.Logger
	HTTP     *http.Client
	OnQuota  func(Quota)
}

type Quota struct {
	ARGRemaining int
	ARGResets    time.Duration
	ARMRemaining int
	Low          bool
}

type Client struct {
	cred     azcore.TokenCredential
	http     *http.Client
	endpoint string
	tenantID string
	readOnly bool
	logger   *slog.Logger
	onQuota  func(Quota)
	mu       sync.Mutex
	quota    Quota
	token    azcore.AccessToken
	tokens   map[string]azcore.AccessToken
}

func New(cred azcore.TokenCredential, opts Options) *Client {
	if opts.Endpoint == "" {
		opts.Endpoint = "https://management.azure.com"
	}
	if opts.HTTP == nil {
		opts.HTTP = &http.Client{Timeout: 60 * time.Second}
	}
	if opts.Logger == nil {
		opts.Logger = slog.Default()
	}
	return &Client{
		cred:     cred,
		http:     opts.HTTP,
		endpoint: strings.TrimRight(opts.Endpoint, "/"),
		tenantID: opts.TenantID,
		readOnly: opts.ReadOnly,
		logger:   opts.Logger,
		onQuota:  opts.OnQuota,
		tokens:   map[string]azcore.AccessToken{},
	}
}

func (c *Client) Endpoint() string { return c.endpoint }
func (c *Client) TenantID() string { return c.tenantID }
func (c *Client) ReadOnly() bool   { return c.readOnly }

func (c *Client) Quota() Quota {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.quota
}

func (c *Client) Get(ctx context.Context, path string) ([]byte, http.Header, error) {
	return c.do(ctx, http.MethodGet, path, nil, true)
}

func (c *Client) PostJSON(ctx context.Context, path string, body any) ([]byte, http.Header, error) {
	raw, err := json.Marshal(body)
	if err != nil {
		return nil, nil, err
	}
	return c.do(ctx, http.MethodPost, path, raw, true)
}

func (c *Client) PostWrite(ctx context.Context, path string) ([]byte, http.Header, error) {
	if c.readOnly {
		return nil, nil, fmt.Errorf("read-only mode: write blocked")
	}
	return c.do(ctx, http.MethodPost, path, nil, false)
}

func (c *Client) TokenFor(ctx context.Context, scope string) (string, error) {
	if scope == "" || scope == auth.ARMScope {
		return c.accessToken(ctx)
	}
	c.mu.Lock()
	tok := c.tokens[scope]
	c.mu.Unlock()
	if tok.Token != "" && time.Until(tok.ExpiresOn) > 2*time.Minute {
		return tok.Token, nil
	}
	if c.cred == nil {
		return "", fmt.Errorf("no credential")
	}
	got, err := c.cred.GetToken(ctx, policy.TokenRequestOptions{
		Scopes:   []string{scope},
		TenantID: c.tenantID,
	})
	if err != nil {
		return "", err
	}
	c.mu.Lock()
	c.tokens[scope] = got
	c.mu.Unlock()
	c.logger.Info("token acquired", "tenant", c.tenantID, "expires", got.ExpiresOn.UTC().Format(time.RFC3339))
	return got.Token, nil
}

func (c *Client) GetAbsolute(ctx context.Context, rawURL, scope string) ([]byte, http.Header, error) {
	token, err := c.TokenFor(ctx, scope)
	if err != nil {
		return nil, nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, resp.Header, err
	}
	if resp.StatusCode >= 400 {
		return raw, resp.Header, parseAPIError(http.MethodGet, rawURL, resp.StatusCode, raw)
	}
	return raw, resp.Header, nil
}

func (c *Client) PollAsync(ctx context.Context, hdr http.Header) error {
	if hdr == nil {
		return nil
	}
	target := hdr.Get("Azure-AsyncOperation")
	if target == "" {
		target = hdr.Get("Location")
	}
	if target == "" {
		return nil
	}
	deadline := time.Now().Add(10 * time.Minute)
	for time.Now().Before(deadline) {
		raw, next, err := c.Get(ctx, target)
		if err != nil {
			return err
		}
		var st struct {
			Status string `json:"status"`
		}
		_ = json.Unmarshal(raw, &st)
		switch strings.ToLower(st.Status) {
		case "succeeded", "success":
			return nil
		case "failed", "canceled", "cancelled":
			return fmt.Errorf("async operation %s", st.Status)
		case "inprogress", "running", "accepted":
		default:
			if st.Status == "" && next.Get("Azure-AsyncOperation") == "" && next.Get("Location") == "" {
				return nil
			}
		}
		wait := retryAfter(next)
		if wait <= 0 {
			wait = 2 * time.Second
		}
		timer := time.NewTimer(wait)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}
	return fmt.Errorf("async operation timed out")
}

func (c *Client) do(ctx context.Context, method, path string, body []byte, retry bool) ([]byte, http.Header, error) {
	var last error
	attempts := 1
	if retry && method != http.MethodPut && method != http.MethodPatch && method != http.MethodDelete {
		attempts = 4
	}
	for i := 0; i < attempts; i++ {
		raw, hdr, err := c.roundTrip(ctx, method, path, body)
		if err == nil {
			return raw, hdr, nil
		}
		last = err
		var api *APIError
		if !AsAPIError(err, &api) || api.Status != http.StatusTooManyRequests || i == attempts-1 {
			return raw, hdr, err
		}
		wait := retryAfter(hdr)
		c.logger.Info("azure 429", "path", path, "wait", wait.String())
		timer := time.NewTimer(wait)
		select {
		case <-ctx.Done():
			timer.Stop()
			return nil, hdr, ctx.Err()
		case <-timer.C:
		}
	}
	return nil, nil, last
}

func (c *Client) roundTrip(ctx context.Context, method, path string, body []byte) ([]byte, http.Header, error) {
	token, err := c.accessToken(ctx)
	if err != nil {
		return nil, nil, err
	}
	url := path
	if !strings.HasPrefix(path, "http://") && !strings.HasPrefix(path, "https://") {
		url = c.endpoint + path
	}
	var rdr io.Reader
	if body != nil {
		rdr = bytes.NewReader(body)
	}
	req, err := http.NewRequestWithContext(ctx, method, url, rdr)
	if err != nil {
		return nil, nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, resp.Header, err
	}
	c.observeQuota(resp.Header)
	c.logger.Info("azure", "method", method, "path", redactPath(path), "status", resp.StatusCode)
	if resp.StatusCode >= 400 {
		return raw, resp.Header, parseAPIError(method, path, resp.StatusCode, raw)
	}
	return raw, resp.Header, nil
}

func (c *Client) accessToken(ctx context.Context) (string, error) {
	c.mu.Lock()
	tok := c.token
	c.mu.Unlock()
	if tok.Token != "" && time.Until(tok.ExpiresOn) > 2*time.Minute {
		return tok.Token, nil
	}
	if c.cred == nil {
		return "", fmt.Errorf("no credential")
	}
	got, err := c.cred.GetToken(ctx, policy.TokenRequestOptions{
		Scopes:   []string{auth.ARMScope},
		TenantID: c.tenantID,
	})
	if err != nil {
		return "", err
	}
	c.mu.Lock()
	c.token = got
	c.mu.Unlock()
	c.logger.Info("token acquired", "tenant", c.tenantID, "expires", got.ExpiresOn.UTC().Format(time.RFC3339))
	return got.Token, nil
}

func (c *Client) observeQuota(h http.Header) {
	q := c.Quota()
	if v := h.Get("x-ms-user-quota-remaining"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			q.ARGRemaining = n
		}
	}
	if v := h.Get("x-ms-user-quota-resets-after"); v != "" {
		if d, err := time.ParseDuration(strings.ReplaceAll(v, ":", "h") + "0s"); err == nil {
			q.ARGResets = d
		} else if d, err := parseHMS(v); err == nil {
			q.ARGResets = d
		}
	}
	for k, vals := range h {
		if strings.HasPrefix(strings.ToLower(k), "x-ms-ratelimit-remaining-") && len(vals) > 0 {
			if n, err := strconv.Atoi(vals[0]); err == nil {
				if q.ARMRemaining == 0 || n < q.ARMRemaining {
					q.ARMRemaining = n
				}
			}
		}
	}
	q.Low = (q.ARGRemaining > 0 && q.ARGRemaining <= 3) || (q.ARMRemaining > 0 && q.ARMRemaining <= 20)
	c.mu.Lock()
	c.quota = q
	c.mu.Unlock()
	if c.onQuota != nil {
		c.onQuota(q)
	}
}

func retryAfter(h http.Header) time.Duration {
	if h == nil {
		return time.Second
	}
	if v := h.Get("Retry-After"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return time.Duration(n) * time.Second
		}
	}
	if v := h.Get("x-ms-user-quota-resets-after"); v != "" {
		if d, err := parseHMS(v); err == nil {
			return d
		}
	}
	return time.Second
}

func parseHMS(v string) (time.Duration, error) {
	parts := strings.Split(v, ":")
	if len(parts) != 3 {
		return 0, fmt.Errorf("bad duration %s", v)
	}
	h, err1 := strconv.Atoi(parts[0])
	m, err2 := strconv.Atoi(parts[1])
	s, err3 := strconv.Atoi(parts[2])
	if err1 != nil || err2 != nil || err3 != nil {
		return 0, fmt.Errorf("bad duration %s", v)
	}
	return time.Duration(h)*time.Hour + time.Duration(m)*time.Minute + time.Duration(s)*time.Second, nil
}

func redactPath(path string) string {
	return path
}

type StaticCredential struct {
	Token string
}

func (s StaticCredential) GetToken(ctx context.Context, opts policy.TokenRequestOptions) (azcore.AccessToken, error) {
	tok := s.Token
	if tok == "" {
		tok = "fake-token"
	}
	return azcore.AccessToken{Token: tok, ExpiresOn: time.Now().Add(time.Hour)}, nil
}
