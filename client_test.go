package igamingtools

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

const testKey = "test-key-123"

// fakeAPI serves canned bodies by path and records the last request.
type fakeAPI struct {
	t       *testing.T
	status  int
	body    string
	lastReq *http.Request
}

func (f *fakeAPI) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.lastReq = r
	w.Header().Set("Content-Type", "application/json")
	if f.status != 0 {
		w.WriteHeader(f.status)
	}
	_, _ = w.Write([]byte(f.body))
}

func newTest(t *testing.T, status int, body string) (*Client, *fakeAPI) {
	t.Helper()
	f := &fakeAPI{t: t, status: status, body: body}
	srv := httptest.NewServer(f)
	t.Cleanup(srv.Close)
	return NewClient(testKey, WithBaseURL(srv.URL+"/api/v1/"), WithHTTPClient(srv.Client())), f
}

func TestSearchSlots(t *testing.T) {
	body := `{"next":"https://i-gaming.tools/api/v1/slots/?cursor=cD0xMjM%3D&search=bass","previous":null,
	"results":[{"slug":"big-bass","name":"Big Bass","provider":{"slug":"pragmatic-play","name":"Pragmatic Play"},
	"game_category":"video_slot","rtp_default":"96.71","volatility":"high","max_win":2100,"mechanic":"lines",
	"release_date":null,"demo_url":null,"updated_at":"2026-01-01T00:00:00Z","trend":"up"}]}`
	c, f := newTest(t, 200, body)
	page, err := c.SearchSlots(context.Background(), &SlotSearchParams{
		Search: "bass", Provider: "pragmatic-play", HasBonusBuy: Bool(true), RTPMin: Float(96), RTPMax: Float(96.5),
		Volatility: "high", Ordering: "-release_date", PageSize: 10, Cursor: "abc",
	})
	if err != nil {
		t.Fatal(err)
	}
	if f.lastReq.URL.Path != "/api/v1/slots/" {
		t.Errorf("path = %q", f.lastReq.URL.Path)
	}
	want := url.Values{
		"search": {"bass"}, "provider": {"pragmatic-play"}, "has_bonus_buy": {"true"}, "rtp_min": {"96"},
		"rtp_max": {"96.5"}, "volatility": {"high"}, "ordering": {"-release_date"}, "page_size": {"10"}, "cursor": {"abc"},
	}
	if got := f.lastReq.URL.Query(); got.Encode() != want.Encode() {
		t.Errorf("query = %v, want %v", got, want)
	}
	if len(page.Results) != 1 || page.Results[0].Slug != "big-bass" || page.Results[0].Provider.Slug != "pragmatic-play" {
		t.Fatalf("results = %+v", page.Results)
	}
	s := page.Results[0]
	if s.RTPDefault != "96.71" || s.MaxWin == nil || *s.MaxWin != 2100 || s.ReleaseDate != "" {
		t.Errorf("slot = %+v", s)
	}
	if !strings.Contains(string(s.Raw), `"trend":"up"`) {
		t.Errorf("raw lost unmodelled field: %s", s.Raw)
	}
	if page.NextCursor != "cD0xMjM=" {
		t.Errorf("NextCursor = %q", page.NextCursor)
	}
}

func TestSearchSlotsNilParamsAndLastPage(t *testing.T) {
	c, f := newTest(t, 200, `{"next":null,"previous":null,"results":[]}`)
	page, err := c.SearchSlots(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if f.lastReq.URL.RawQuery != "" {
		t.Errorf("query = %q, want empty", f.lastReq.URL.RawQuery)
	}
	if page.NextCursor != "" || len(page.Results) != 0 {
		t.Errorf("page = %+v", page)
	}
}

func TestCursorOf(t *testing.T) {
	cases := map[string]string{
		"": "",
		"https://i-gaming.tools/api/v1/providers/?cursor=cD00ODY%3D":             "cD00ODY=",
		"https://i-gaming.tools/api/v1/news/?page_size=5&cursor=xyz&language=en": "xyz",
		"https://i-gaming.tools/api/v1/news/?page_size=5":                        "",
		"::not a url": "",
	}
	for in, want := range cases {
		if got := cursorOf(in); got != want {
			t.Errorf("cursorOf(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestGetSlot(t *testing.T) {
	body := `{"data":{"slug":"big-bass","name":"Big Bass","provider":{"slug":"pp","name":"PP"},"rtp_default":"96.50",
	"rtp_variants":[{"rtp":"96.50","variant":"default","condition_note":"","is_default":true}],"reels":5,"rows":3,
	"has_bonus_buy":"yes","bonus_buys":[{"label":"Free Spins","cost":"100.00","effect":"10 spins","is_default":true}],
	"themes":[{"slug":"fishing","name":"Fishing"}],"features":[],"status":"active"},
	"spec_sheet":{"source":"x"},"assets":{"icon":null}}`
	c, f := newTest(t, 200, body)
	d, err := c.GetSlot(context.Background(), " /big-bass/ ")
	if err != nil {
		t.Fatal(err)
	}
	if f.lastReq.URL.Path != "/api/v1/slots/big-bass/" {
		t.Errorf("path = %q", f.lastReq.URL.Path)
	}
	if d.Data.Slug != "big-bass" || len(d.Data.RTPVariants) != 1 || d.Data.Reels == nil || *d.Data.Reels != 5 ||
		d.Data.HasBonusBuy != "yes" || d.Data.BonusBuys[0].Cost != "100.00" || d.Data.Themes[0].Slug != "fishing" {
		t.Errorf("data = %+v", d.Data)
	}
	if !strings.Contains(string(d.Data.Raw), `"status":"active"`) || string(d.SpecSheet) != `{"source":"x"}` {
		t.Errorf("raw = %s / %s", d.Data.Raw, d.SpecSheet)
	}
}

func TestListProviders(t *testing.T) {
	body := `{"next":"https://i-gaming.tools/api/v1/providers/?cursor=cD00ODY%3D","previous":null,
	"results":[{"slug":"netent","kind":"slot_provider","name":"NetEnt","aliases":["Net Entertainment"],"news_count":12}]}`
	c, f := newTest(t, 200, body)
	page, err := c.ListProviders(context.Background(), &BrandListParams{Search: "net", Country: "Sweden", PageSize: 1})
	if err != nil {
		t.Fatal(err)
	}
	if f.lastReq.URL.Path != "/api/v1/providers/" || f.lastReq.URL.RawQuery != "country=Sweden&page_size=1&search=net" {
		t.Errorf("request = %s", f.lastReq.URL)
	}
	if page.Results[0].Name != "NetEnt" || page.Results[0].NewsCount != 12 || page.Results[0].Aliases[0] != "Net Entertainment" {
		t.Errorf("results = %+v", page.Results)
	}
	if page.NextCursor != "cD00ODY=" {
		t.Errorf("NextCursor = %q", page.NextCursor)
	}
}

func TestGetProvider(t *testing.T) {
	body := `{"slug":"netent","kind":"slot_provider","name":"NetEnt","aliases":[],"tagline":"t","about_html":"",
	"firmographics":{"hq":"Stockholm"},"company":{},"links":{},"assets":{},"hosts":[{"host":"netent.com","display_name":"NetEnt"}],
	"counts":{"slots":300,"jobs":2,"news":12,"team":0,"has_demand":true},"verified_at":null,"updated_at":"2026-01-01T00:00:00Z"}`
	c, f := newTest(t, 200, body)
	p, err := c.GetProvider(context.Background(), "netent")
	if err != nil {
		t.Fatal(err)
	}
	if f.lastReq.URL.Path != "/api/v1/providers/netent/" {
		t.Errorf("path = %q", f.lastReq.URL.Path)
	}
	if p.Name != "NetEnt" || p.Counts.Slots != 300 || !p.Counts.HasDemand || p.Hosts[0].Host != "netent.com" ||
		string(p.Firmographics) != `{"hq":"Stockholm"}` || len(p.Raw) == 0 {
		t.Errorf("provider = %+v", p)
	}
}

func TestListRegulators(t *testing.T) {
	body := `{"next":null,"previous":null,"results":[{"slug":"mga","kind":"regulator","name":"Malta Gaming Authority","aliases":["MGA"],"news_count":3}]}`
	c, f := newTest(t, 200, body)
	page, err := c.ListRegulators(context.Background(), &BrandListParams{Country: "Malta"})
	if err != nil {
		t.Fatal(err)
	}
	if f.lastReq.URL.Path != "/api/v1/regulators/" || f.lastReq.URL.Query().Get("country") != "Malta" {
		t.Errorf("request = %s", f.lastReq.URL)
	}
	if page.Results[0].Slug != "mga" || page.NextCursor != "" {
		t.Errorf("page = %+v", page)
	}
}

func TestListNews(t *testing.T) {
	body := `{"next":"https://i-gaming.tools/api/v1/news/?cursor=n2","previous":null,"results":[{"id":"a1","title_en":"Launch",
	"published_at":"2026-12-01T10:00:00Z","discovered_at":"2026-12-01T11:00:00Z","language":"en",
	"brand":{"slug":"netent","name":"NetEnt","kind":"slot_provider"},"host":"netent.com","url":"https://netent.com/n"}]}`
	c, f := newTest(t, 200, body)
	page, err := c.ListNews(context.Background(), &NewsListParams{BrandSlug: "netent", Language: "en",
		PublishedAfter: "2026-11-01T00:00:00Z", PublishedBefore: "2026-12-02T00:00:00Z"})
	if err != nil {
		t.Fatal(err)
	}
	q := f.lastReq.URL.Query()
	if f.lastReq.URL.Path != "/api/v1/news/" || q.Get("brand_slug") != "netent" || q.Get("language") != "en" ||
		q.Get("published_after") != "2026-11-01T00:00:00Z" || q.Get("published_before") != "2026-12-02T00:00:00Z" {
		t.Errorf("request = %s", f.lastReq.URL)
	}
	n := page.Results[0]
	if n.ID != "a1" || n.Brand == nil || n.Brand.Kind != "slot_provider" || page.NextCursor != "n2" {
		t.Errorf("page = %+v", page)
	}
}

func TestHeaders(t *testing.T) {
	c, f := newTest(t, 200, `{"next":null,"results":[]}`)
	if _, err := c.ListRegulators(context.Background(), nil); err != nil {
		t.Fatal(err)
	}
	if got := f.lastReq.Header.Get("Authorization"); got != "Token "+testKey {
		t.Errorf("Authorization = %q", got)
	}
	if got := f.lastReq.Header.Get("Accept"); got != "application/json" {
		t.Errorf("Accept = %q", got)
	}
	if got := f.lastReq.Header.Get("User-Agent"); got != "igaming-tools-go/"+Version {
		t.Errorf("User-Agent = %q", got)
	}
}

func TestNoAPIKey(t *testing.T) {
	c := NewClient("   ", WithBaseURL("http://127.0.0.1:1"))
	if _, err := c.ListNews(context.Background(), nil); !errors.Is(err, ErrNoAPIKey) {
		t.Errorf("err = %v, want ErrNoAPIKey", err)
	}
}

func TestAPIErrors(t *testing.T) {
	cases := []struct {
		status int
		body   string
		detail string
	}{
		{401, `{"detail":"Invalid token."}`, "Invalid token."},
		{404, `{"detail":"Not found."}`, "Not found."},
		{400, `{"rtp_min":["A valid number is required."],"ordering":["Bad choice.","Second."]}`,
			"ordering: Bad choice. Second.; rtp_min: A valid number is required."},
		{502, `<html>bad gateway</html>`, "Bad Gateway"},
		{400, `["oops"]`, "[oops]"},
	}
	for _, tc := range cases {
		c, _ := newTest(t, tc.status, tc.body)
		_, err := c.GetProvider(context.Background(), "x")
		var apiErr *APIError
		if !errors.As(err, &apiErr) {
			t.Fatalf("status %d: err = %v, want *APIError", tc.status, err)
		}
		if apiErr.StatusCode != tc.status || apiErr.Detail != tc.detail {
			t.Errorf("got %d %q, want %d %q", apiErr.StatusCode, apiErr.Detail, tc.status, tc.detail)
		}
		if strings.Contains(err.Error(), testKey) {
			t.Errorf("error text leaks the key: %v", err)
		}
	}
}

func TestUnexpectedListAnswer(t *testing.T) {
	c, _ := newTest(t, 200, `{"detail":"weird"}`)
	if _, err := c.ListProviders(context.Background(), nil); err == nil || !strings.Contains(err.Error(), "unexpected list answer") {
		t.Errorf("err = %v", err)
	}
	c, _ = newTest(t, 200, `not json`)
	if _, err := c.GetSlot(context.Background(), "x"); err == nil || !strings.Contains(err.Error(), "not the expected JSON") {
		t.Errorf("err = %v", err)
	}
}

func TestSlugValidation(t *testing.T) {
	c, f := newTest(t, 200, `{}`)
	for _, slug := range []string{"", "  ", "/", ".", "..", "/../", "a/b", "../etc", "netent/news"} {
		if _, err := c.GetSlot(context.Background(), slug); !errors.Is(err, ErrInvalidSlug) {
			t.Errorf("GetSlot(%q) err = %v, want ErrInvalidSlug", slug, err)
		}
		if _, err := c.GetProvider(context.Background(), slug); !errors.Is(err, ErrInvalidSlug) {
			t.Errorf("GetProvider(%q) err = %v, want ErrInvalidSlug", slug, err)
		}
	}
	if f.lastReq != nil {
		t.Errorf("an invalid slug reached the server: %s", f.lastReq.URL)
	}
	// Other characters are escaped, so they cannot change the path or add a query.
	if _, err := c.GetSlot(context.Background(), "a?b#c"); err != nil {
		t.Fatal(err)
	}
	if f.lastReq.URL.Path != "/api/v1/slots/a?b#c/" || f.lastReq.URL.RawQuery != "" {
		t.Errorf("escaped request = %s", f.lastReq.URL)
	}
}

func TestContextCancel(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-time.After(5 * time.Second):
		}
	}))
	defer srv.Close()
	c := NewClient(testKey, WithBaseURL(srv.URL))
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	_, err := c.ListNews(ctx, nil)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("err = %v, want DeadlineExceeded", err)
	}
}

func TestDefaults(t *testing.T) {
	c := NewClient(testKey)
	if c.baseURL != DefaultBaseURL || c.httpClient.Timeout != DefaultTimeout {
		t.Errorf("defaults = %q %v", c.baseURL, c.httpClient.Timeout)
	}
	if NewClient(testKey, WithHTTPClient(nil)).httpClient == nil {
		t.Error("WithHTTPClient(nil) dropped the client")
	}
}
