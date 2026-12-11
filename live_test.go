//go:build live

package igamingtools

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"
)

// Run with: IGT_API_KEY=... go test -tags live ./...
func liveClient(t *testing.T) *Client {
	t.Helper()
	key := os.Getenv("IGT_API_KEY")
	if key == "" {
		t.Skip("IGT_API_KEY is not set")
	}
	return NewClient(key)
}

func TestLive(t *testing.T) {
	c := liveClient(t)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	slots, err := c.SearchSlots(ctx, &SlotSearchParams{Search: "bass", PageSize: 2})
	if err != nil {
		t.Fatalf("SearchSlots: %v", err)
	}
	if len(slots.Results) == 0 {
		t.Fatal("SearchSlots: no results")
	}
	t.Logf("SearchSlots: %d results, next cursor set: %v", len(slots.Results), slots.NextCursor != "")
	if slots.NextCursor != "" {
		more, err := c.SearchSlots(ctx, &SlotSearchParams{Search: "bass", PageSize: 2, Cursor: slots.NextCursor})
		if err != nil {
			t.Fatalf("SearchSlots page 2: %v", err)
		}
		if len(more.Results) > 0 && more.Results[0].Slug == slots.Results[0].Slug {
			t.Error("page 2 repeats page 1")
		}
	}

	slot, err := c.GetSlot(ctx, slots.Results[0].Slug)
	if err != nil {
		t.Fatalf("GetSlot: %v", err)
	}
	if slot.Data.Slug != slots.Results[0].Slug {
		t.Errorf("GetSlot slug = %q", slot.Data.Slug)
	}

	providers, err := c.ListProviders(ctx, &BrandListParams{PageSize: 2})
	if err != nil {
		t.Fatalf("ListProviders: %v", err)
	}
	if len(providers.Results) == 0 {
		t.Fatal("ListProviders: no results")
	}
	prov, err := c.GetProvider(ctx, providers.Results[0].Slug)
	if err != nil {
		t.Fatalf("GetProvider: %v", err)
	}
	if prov.Slug != providers.Results[0].Slug {
		t.Errorf("GetProvider slug = %q", prov.Slug)
	}

	regs, err := c.ListRegulators(ctx, &BrandListParams{PageSize: 2})
	if err != nil {
		t.Fatalf("ListRegulators: %v", err)
	}
	if len(regs.Results) == 0 {
		t.Fatal("ListRegulators: no results")
	}

	news, err := c.ListNews(ctx, &NewsListParams{Language: "en", PageSize: 2})
	if err != nil {
		t.Fatalf("ListNews: %v", err)
	}
	if len(news.Results) == 0 {
		t.Fatal("ListNews: no results")
	}

	_, err = c.GetSlot(ctx, "no-such-slot-igt-go-client-test")
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != 404 {
		t.Fatalf("GetSlot unknown slug: err = %v, want 404 APIError", err)
	}
	t.Logf("unknown slug: HTTP %d %q", apiErr.StatusCode, apiErr.Detail)

	_, err = NewClient("invalid-key").ListRegulators(ctx, nil)
	if !errors.As(err, &apiErr) || apiErr.StatusCode != 401 && apiErr.StatusCode != 403 {
		t.Fatalf("bad key: err = %v, want 401/403 APIError", err)
	}
	t.Logf("bad key: HTTP %d %q", apiErr.StatusCode, apiErr.Detail)
}
