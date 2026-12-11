# igaming-tools-go

[![Go Reference](https://pkg.go.dev/badge/github.com/igamingtools/igaming-tools-go.svg)](https://pkg.go.dev/github.com/igamingtools/igaming-tools-go)

A Go client for the [iGaming Tools](https://i-gaming.tools/) REST API. The API serves data on online slot games
and the companies behind them: per-slot specs (RTP versions, volatility, max win, bet limits, bonus buys, features,
themes) read from each game's live demo and checked with OCR, game studios and their licence numbers, gambling
regulators, and news published on studio and regulator websites. iGaming Tools publishes data and is not a casino.
This package wraps six read-only calls, uses only the Go standard library and needs Go 1.22 or later.

## Install

```sh
go get github.com/igamingtools/igaming-tools-go
```

## Quick start

Get a free API key at [i-gaming.tools](https://i-gaming.tools/): sign up, confirm your email, then create a key
on the [account page](https://i-gaming.tools/account/).

```go
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	igamingtools "github.com/igamingtools/igaming-tools-go"
)

func main() {
	client := igamingtools.NewClient(os.Getenv("IGT_API_KEY"))
	ctx := context.Background()

	page, err := client.SearchSlots(ctx, &igamingtools.SlotSearchParams{
		Search:      "bass",
		HasBonusBuy: igamingtools.Bool(true),
		RTPMin:      igamingtools.Float(96),
	})
	if err != nil {
		log.Fatal(err)
	}
	for _, s := range page.Results {
		fmt.Println(s.Slug, s.Name, s.Provider.Name, s.RTPDefault)
	}
	if len(page.Results) == 0 {
		return
	}

	slot, err := client.GetSlot(ctx, page.Results[0].Slug)
	if err != nil {
		log.Fatal(err)
	}
	for _, v := range slot.Data.RTPVariants {
		fmt.Println(v.Variant, v.RTP)
	}
}
```

## Methods

| Method | Endpoint | Returns |
|---|---|---|
| `SearchSlots(ctx, *SlotSearchParams)` | `GET /slots/` | `*Page[Slot]` — filter by name, studio, game category, volatility, mechanic, bonus buy, RTP range, release date |
| `GetSlot(ctx, slug)` | `GET /slots/{slug}/` | `*SlotDetail` — RTP versions, volatility, max win, bet limits, bonus buys, features, themes |
| `ListProviders(ctx, *BrandListParams)` | `GET /providers/` | `*Page[Brand]` — studios, by name or country |
| `GetProvider(ctx, slug)` | `GET /providers/{slug}/` | `*Provider` — headquarters, offices, licences, company contacts, counts |
| `ListRegulators(ctx, *BrandListParams)` | `GET /regulators/` | `*Page[Brand]` — gambling regulators, by name or country |
| `ListNews(ctx, *NewsListParams)` | `GET /news/` | `*Page[NewsArticle]` — industry news, newest first, by studio or regulator, language and date |

Params may be `nil`. Zero-valued fields are left out of the request.

Records model the commonly used fields; every record also keeps the full JSON object in `Raw`
(and large nested parts such as `SlotDetail.SpecSheet` or `Provider.Firmographics` stay `json.RawMessage`),
so fields added to the API remain reachable.

### Pagination

List calls return a `Page[T]` with `Results` and `NextCursor`. To get the next page, pass `NextCursor` as
`Cursor` together with the same filters; an empty `NextCursor` means the last page.

```go
params := &igamingtools.BrandListParams{Country: "Malta", PageSize: 50}
for {
	page, err := client.ListProviders(ctx, params)
	if err != nil {
		return err
	}
	// use page.Results
	if page.NextCursor == "" {
		break
	}
	params.Cursor = page.NextCursor
}
```

### Errors

An HTTP error answer comes back as `*igamingtools.APIError` with `StatusCode` and `Detail` (the API's `detail`
message, or field errors joined as `field: message`):

```go
var apiErr *igamingtools.APIError
if errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusNotFound {
	// no such slug
}
```

`ErrNoAPIKey` is returned when the key is empty, and `ErrInvalidSlug` for a slug that is empty, `.`, `..`
or contains `/`; neither sends a request.

### Options

```go
client := igamingtools.NewClient(key,
	igamingtools.WithHTTPClient(&http.Client{Timeout: 10 * time.Second}),
	igamingtools.WithBaseURL("https://i-gaming.tools/api/v1"),
	igamingtools.WithUserAgent("my-app/1.0"),
)
```

The default `http.Client` has a 30-second timeout. Every method also honours the context's deadline and cancellation.

## Tests

```sh
go test ./...                                  # unit tests, no network
IGT_API_KEY=your-key go test -tags live ./...  # one call per method against the live API
```

## Links

- Website: https://i-gaming.tools/
- API documentation: https://i-gaming.tools/docs/
- Source: https://github.com/igamingtools/igaming-tools-go

## License

MIT, see [LICENSE](LICENSE).
