// Package igamingtools is a small client for the iGaming Tools REST API
// (https://i-gaming.tools/docs/): online slot specs, game studios, gambling
// regulators and industry news.
//
// Every request carries the API key as "Authorization: Token <key>". List
// endpoints are cursor-paginated: pass Page.NextCursor back in the params
// (with the same filters) to fetch the next page.
package igamingtools

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"
)

// Version is the version of this client, sent in the User-Agent header.
const Version = "0.1.0"

// DefaultBaseURL is the API root used when no other base URL is set.
const DefaultBaseURL = "https://i-gaming.tools/api/v1"

// DefaultTimeout bounds a whole request when the client builds its own http.Client.
const DefaultTimeout = 30 * time.Second

// maxBody caps how much of a response is read, as a guard against runaway bodies.
const maxBody = 32 << 20

var (
	// ErrNoAPIKey is returned when a request is made without an API key.
	ErrNoAPIKey = errors.New("igamingtools: no API key is set")
	// ErrInvalidSlug is returned for an empty slug, "." or "..", or one containing "/".
	ErrInvalidSlug = errors.New("igamingtools: invalid slug")
)

// APIError is an error answer (HTTP status 400 or above) from the API.
type APIError struct {
	// StatusCode is the HTTP status of the answer.
	StatusCode int
	// Detail is the API's "detail" message, or field errors joined as
	// "field: message; ...", or the HTTP status text when the body is not JSON.
	Detail string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("igamingtools: HTTP %d: %s", e.StatusCode, e.Detail)
}

// Client calls the iGaming Tools API. It is safe for concurrent use.
type Client struct {
	apiKey     string
	baseURL    string
	httpClient *http.Client
	userAgent  string
}

// Option configures a Client.
type Option func(*Client)

// WithHTTPClient sets the http.Client used for requests.
func WithHTTPClient(hc *http.Client) Option {
	return func(c *Client) {
		if hc != nil {
			c.httpClient = hc
		}
	}
}

// WithBaseURL sets the API root, such as "https://i-gaming.tools/api/v1".
func WithBaseURL(u string) Option {
	return func(c *Client) { c.baseURL = strings.TrimRight(u, "/") }
}

// WithUserAgent sets the User-Agent header.
func WithUserAgent(ua string) Option {
	return func(c *Client) { c.userAgent = ua }
}

// NewClient returns a Client that authenticates with apiKey.
// A free key is created at https://i-gaming.tools/account/.
func NewClient(apiKey string, opts ...Option) *Client {
	c := &Client{
		apiKey:     strings.TrimSpace(apiKey),
		baseURL:    DefaultBaseURL,
		httpClient: &http.Client{Timeout: DefaultTimeout},
		userAgent:  "igaming-tools-go/" + Version,
	}
	for _, o := range opts {
		o(c)
	}
	return c
}

// SearchSlots searches slot games. Page.Results holds short slot records.
func (c *Client) SearchSlots(ctx context.Context, p *SlotSearchParams) (*Page[Slot], error) {
	return listPage[Slot](ctx, c, "/slots/", p.values())
}

// GetSlot returns one slot's full record by slug.
func (c *Client) GetSlot(ctx context.Context, slug string) (*SlotDetail, error) {
	s, err := cleanSlug(slug)
	if err != nil {
		return nil, err
	}
	var out SlotDetail
	if err := c.get(ctx, "/slots/"+url.PathEscape(s)+"/", nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ListProviders lists slot game studios.
func (c *Client) ListProviders(ctx context.Context, p *BrandListParams) (*Page[Brand], error) {
	return listPage[Brand](ctx, c, "/providers/", p.values())
}

// GetProvider returns one studio's profile by slug.
func (c *Client) GetProvider(ctx context.Context, slug string) (*Provider, error) {
	s, err := cleanSlug(slug)
	if err != nil {
		return nil, err
	}
	var out Provider
	if err := c.get(ctx, "/providers/"+url.PathEscape(s)+"/", nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ListRegulators lists gambling regulators.
func (c *Client) ListRegulators(ctx context.Context, p *BrandListParams) (*Page[Brand], error) {
	return listPage[Brand](ctx, c, "/regulators/", p.values())
}

// ListNews lists industry news articles, newest first.
func (c *Client) ListNews(ctx context.Context, p *NewsListParams) (*Page[NewsArticle], error) {
	return listPage[NewsArticle](ctx, c, "/news/", p.values())
}

// rawPage is the wire shape of a cursor-paginated list.
type rawPage[T any] struct {
	Next    *string `json:"next"`
	Results *[]T    `json:"results"`
}

func listPage[T any](ctx context.Context, c *Client, path string, q url.Values) (*Page[T], error) {
	var rp rawPage[T]
	if err := c.get(ctx, path, q, &rp); err != nil {
		return nil, err
	}
	if rp.Results == nil {
		return nil, fmt.Errorf("igamingtools: unexpected list answer from %s: no results", path)
	}
	p := &Page[T]{Results: *rp.Results}
	if rp.Next != nil {
		p.NextCursor = cursorOf(*rp.Next)
	}
	return p, nil
}

// cursorOf extracts the "cursor" query parameter from a "next" URL.
func cursorOf(next string) string {
	if next == "" {
		return ""
	}
	u, err := url.Parse(next)
	if err != nil {
		return ""
	}
	return u.Query().Get("cursor")
}

// cleanSlug mirrors the reference client: trim spaces and slashes, then
// reject an empty slug, "." or "..", and any slug with a "/" inside.
func cleanSlug(slug string) (string, error) {
	s := strings.Trim(strings.TrimSpace(slug), "/")
	if s == "" || s == "." || s == ".." || strings.Contains(s, "/") {
		return "", fmt.Errorf("%w: %q", ErrInvalidSlug, slug)
	}
	return s, nil
}

func (c *Client) get(ctx context.Context, path string, q url.Values, out any) error {
	if c.apiKey == "" {
		return ErrNoAPIKey
	}
	u := c.baseURL + path
	if len(q) > 0 {
		u += "?" + q.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return fmt.Errorf("igamingtools: build request: %w", err)
	}
	req.Header.Set("Authorization", "Token "+c.apiKey)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", c.userAgent)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		// The URL holds no secret (the key travels in a header), so the
		// transport error is safe to wrap as is.
		return fmt.Errorf("igamingtools: request failed: %w", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBody))
	if err != nil {
		return fmt.Errorf("igamingtools: read response: %w", err)
	}
	if resp.StatusCode >= 400 {
		return &APIError{StatusCode: resp.StatusCode, Detail: detailOf(resp.StatusCode, body)}
	}
	if err := json.Unmarshal(body, out); err != nil {
		return fmt.Errorf("igamingtools: answer is not the expected JSON: %w", err)
	}
	return nil
}

// detailOf words an error body the way DRF shapes it: {"detail": "..."} or
// {"field": ["message", ...]}. Field keys are sorted so the text is stable.
func detailOf(status int, body []byte) string {
	var v any
	if err := json.Unmarshal(body, &v); err != nil {
		if t := http.StatusText(status); t != "" {
			return t
		}
		return "error"
	}
	m, ok := v.(map[string]any)
	if !ok {
		s := fmt.Sprint(v)
		if len(s) > 300 {
			s = s[:300]
		}
		return s
	}
	if d, ok := m["detail"]; ok {
		return fmt.Sprint(d)
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		val := m[k]
		if list, ok := val.([]any); ok {
			strs := make([]string, len(list))
			for i, x := range list {
				strs[i] = fmt.Sprint(x)
			}
			parts = append(parts, k+": "+strings.Join(strs, " "))
		} else {
			parts = append(parts, fmt.Sprintf("%s: %v", k, val))
		}
	}
	return strings.Join(parts, "; ")
}
