package igamingtools

import (
	"encoding/json"
	"net/url"
	"strconv"
)

// Page is one page of a cursor-paginated list.
type Page[T any] struct {
	Results []T
	// NextCursor continues the list; it is empty on the last page.
	// Pass it back in the params together with the same filters.
	NextCursor string
}

// BrandRef is a short reference to a studio or regulator.
type BrandRef struct {
	Slug string `json:"slug"`
	Name string `json:"name"`
	Kind string `json:"kind,omitempty"`
}

// Slot is a short slot record from SearchSlots.
// Raw holds the whole JSON object, including fields not modelled here.
type Slot struct {
	Slug         string   `json:"slug"`
	Name         string   `json:"name"`
	Provider     BrandRef `json:"provider"`
	GameCategory string   `json:"game_category"`
	// RTPDefault is a decimal string such as "96.50", or empty when unknown.
	RTPDefault  string `json:"rtp_default"`
	Volatility  string `json:"volatility"`
	MaxWin      *int   `json:"max_win"`
	Mechanic    string `json:"mechanic"`
	ReleaseDate string `json:"release_date"`
	DemoURL     string `json:"demo_url"`
	UpdatedAt   string `json:"updated_at"`

	Raw json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes the modelled fields and keeps the raw object.
func (s *Slot) UnmarshalJSON(b []byte) error {
	type plain Slot
	if err := json.Unmarshal(b, (*plain)(s)); err != nil {
		return err
	}
	s.Raw = append(json.RawMessage(nil), b...)
	return nil
}

// RTPVariant is one RTP version an operator can choose.
type RTPVariant struct {
	RTP           string `json:"rtp"`
	Variant       string `json:"variant"`
	ConditionNote string `json:"condition_note"`
	IsDefault     bool   `json:"is_default"`
}

// BonusBuy is one bonus buy option.
type BonusBuy struct {
	Label     string `json:"label"`
	Cost      string `json:"cost"`
	Effect    string `json:"effect"`
	IsDefault bool   `json:"is_default"`
}

// Tag is a theme or feature.
type Tag struct {
	Slug string `json:"slug"`
	Name string `json:"name"`
}

// SlotData is the main part of a slot's full record.
// Raw holds the whole "data" object, including fields not modelled here.
type SlotData struct {
	Slug          string       `json:"slug"`
	Name          string       `json:"name"`
	Provider      BrandRef     `json:"provider"`
	GameCategory  string       `json:"game_category"`
	RTPDefault    string       `json:"rtp_default"`
	RTPVariants   []RTPVariant `json:"rtp_variants"`
	Volatility    string       `json:"volatility"`
	MaxWin        *int         `json:"max_win"`
	Mechanic      string       `json:"mechanic"`
	MechanicValue *int         `json:"mechanic_value"`
	Reels         *int         `json:"reels"`
	Rows          *int         `json:"rows"`
	ReleaseDate   string       `json:"release_date"`
	MinBet        string       `json:"min_bet"`
	MaxBet        string       `json:"max_bet"`
	Currency      string       `json:"currency"`
	// HasBonusBuy is "yes", "no" or "unknown".
	HasBonusBuy string     `json:"has_bonus_buy"`
	BonusBuys   []BonusBuy `json:"bonus_buys"`
	Themes      []Tag      `json:"themes"`
	Features    []Tag      `json:"features"`
	CapturedAt  string     `json:"captured_at"`

	Raw json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes the modelled fields and keeps the raw object.
func (d *SlotData) UnmarshalJSON(b []byte) error {
	type plain SlotData
	if err := json.Unmarshal(b, (*plain)(d)); err != nil {
		return err
	}
	d.Raw = append(json.RawMessage(nil), b...)
	return nil
}

// SlotDetail is a slot's full record from GetSlot.
type SlotDetail struct {
	Data SlotData `json:"data"`
	// SpecSheet holds symbols, modes, palette and accessibility notes.
	SpecSheet json.RawMessage `json:"spec_sheet"`
	// Assets holds screenshots and the icon.
	Assets json.RawMessage `json:"assets"`
}

// Brand is a short studio or regulator record from ListProviders and ListRegulators.
type Brand struct {
	Slug      string   `json:"slug"`
	Kind      string   `json:"kind"`
	Name      string   `json:"name"`
	Aliases   []string `json:"aliases"`
	NewsCount int      `json:"news_count"`

	Raw json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes the modelled fields and keeps the raw object.
func (b *Brand) UnmarshalJSON(data []byte) error {
	type plain Brand
	if err := json.Unmarshal(data, (*plain)(b)); err != nil {
		return err
	}
	b.Raw = append(json.RawMessage(nil), data...)
	return nil
}

// Host is a public web host operated by a studio.
type Host struct {
	Host        string `json:"host"`
	DisplayName string `json:"display_name"`
}

// ProviderCounts says how much of each sub-resource a studio has.
type ProviderCounts struct {
	Slots     int  `json:"slots"`
	Jobs      int  `json:"jobs"`
	News      int  `json:"news"`
	Team      int  `json:"team"`
	HasDemand bool `json:"has_demand"`
}

// Provider is a studio's profile from GetProvider. Firmographics (headquarters,
// offices, licences), company contacts, links and assets are kept as raw JSON.
type Provider struct {
	Slug          string          `json:"slug"`
	Kind          string          `json:"kind"`
	Name          string          `json:"name"`
	Aliases       []string        `json:"aliases"`
	Tagline       string          `json:"tagline"`
	AboutHTML     string          `json:"about_html"`
	Counts        ProviderCounts  `json:"counts"`
	Hosts         []Host          `json:"hosts"`
	Firmographics json.RawMessage `json:"firmographics"`
	Company       json.RawMessage `json:"company"`
	Links         json.RawMessage `json:"links"`
	Assets        json.RawMessage `json:"assets"`
	VerifiedAt    string          `json:"verified_at"`
	UpdatedAt     string          `json:"updated_at"`

	Raw json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes the modelled fields and keeps the raw object.
func (p *Provider) UnmarshalJSON(b []byte) error {
	type plain Provider
	if err := json.Unmarshal(b, (*plain)(p)); err != nil {
		return err
	}
	p.Raw = append(json.RawMessage(nil), b...)
	return nil
}

// NewsArticle is a short news record from ListNews.
type NewsArticle struct {
	ID          string    `json:"id"`
	TitleEN     string    `json:"title_en"`
	PublishedAt string    `json:"published_at"`
	Language    string    `json:"language"`
	Brand       *BrandRef `json:"brand"`
	Host        string    `json:"host"`
	URL         string    `json:"url"`

	Raw json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes the modelled fields and keeps the raw object.
func (n *NewsArticle) UnmarshalJSON(b []byte) error {
	type plain NewsArticle
	if err := json.Unmarshal(b, (*plain)(n)); err != nil {
		return err
	}
	n.Raw = append(json.RawMessage(nil), b...)
	return nil
}

// Bool returns a pointer to v, for optional boolean filters.
func Bool(v bool) *bool { return &v }

// Float returns a pointer to v, for optional numeric filters.
func Float(v float64) *float64 { return &v }

// SlotSearchParams filters SearchSlots. Zero values are left out of the request.
type SlotSearchParams struct {
	// Search matches part of the slot name or one of its aliases, case-insensitive.
	Search string
	// Provider is a studio slug from ListProviders, matched exactly.
	Provider string
	// GameCategory: video_slot, crash, instant_win, scratch, table, live, other, unknown.
	GameCategory string
	// Volatility: low, med_low, medium, med_high, high, very_high.
	Volatility string
	// Mechanic: lines, ways, variable_ways, megaways, cluster, scatter_pays.
	Mechanic string
	// HasBonusBuy keeps slots with (true) or without (false) a bonus buy.
	HasBonusBuy *bool
	// RTPMin and RTPMax bound the default RTP percentage, such as 96.
	RTPMin, RTPMax *float64
	// ReleasedAfter and ReleasedBefore are YYYY-MM-DD dates, inclusive.
	ReleasedAfter, ReleasedBefore string
	// Ordering: release_date, -release_date, captured_at, -captured_at.
	Ordering string
	// PageSize is 1 to 100; 0 uses the server default.
	PageSize int
	// Cursor is a Page.NextCursor from a previous call.
	Cursor string
}

func (p *SlotSearchParams) values() url.Values {
	q := url.Values{}
	if p == nil {
		return q
	}
	setStr(q, "search", p.Search)
	setStr(q, "provider", p.Provider)
	setStr(q, "game_category", p.GameCategory)
	setStr(q, "volatility", p.Volatility)
	setStr(q, "mechanic", p.Mechanic)
	if p.HasBonusBuy != nil {
		q.Set("has_bonus_buy", strconv.FormatBool(*p.HasBonusBuy))
	}
	if p.RTPMin != nil {
		q.Set("rtp_min", strconv.FormatFloat(*p.RTPMin, 'f', -1, 64))
	}
	if p.RTPMax != nil {
		q.Set("rtp_max", strconv.FormatFloat(*p.RTPMax, 'f', -1, 64))
	}
	setStr(q, "released_after", p.ReleasedAfter)
	setStr(q, "released_before", p.ReleasedBefore)
	setStr(q, "ordering", p.Ordering)
	setPage(q, p.PageSize, p.Cursor)
	return q
}

// BrandListParams filters ListProviders and ListRegulators.
type BrandListParams struct {
	// Search matches part of the name or one of its aliases.
	Search string
	// Country is a country name, matched exactly.
	Country  string
	PageSize int
	Cursor   string
}

func (p *BrandListParams) values() url.Values {
	q := url.Values{}
	if p == nil {
		return q
	}
	setStr(q, "search", p.Search)
	setStr(q, "country", p.Country)
	setPage(q, p.PageSize, p.Cursor)
	return q
}

// NewsListParams filters ListNews.
type NewsListParams struct {
	// BrandSlug is a studio or regulator slug.
	BrandSlug string
	// Language is the ISO 639-1 language of the original article, such as "en".
	Language string
	// PublishedAfter (inclusive) and PublishedBefore (exclusive) are ISO 8601 times.
	PublishedAfter, PublishedBefore string
	PageSize                        int
	Cursor                          string
}

func (p *NewsListParams) values() url.Values {
	q := url.Values{}
	if p == nil {
		return q
	}
	setStr(q, "brand_slug", p.BrandSlug)
	setStr(q, "language", p.Language)
	setStr(q, "published_after", p.PublishedAfter)
	setStr(q, "published_before", p.PublishedBefore)
	setPage(q, p.PageSize, p.Cursor)
	return q
}

func setStr(q url.Values, k, v string) {
	if v != "" {
		q.Set(k, v)
	}
}

func setPage(q url.Values, size int, cursor string) {
	if size > 0 {
		q.Set("page_size", strconv.Itoa(size))
	}
	setStr(q, "cursor", cursor)
}
