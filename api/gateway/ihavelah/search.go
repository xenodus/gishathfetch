package ihavelah

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"

	"mtg-price-checker-sg/gateway"
	"mtg-price-checker-sg/gateway/util"
	"mtg-price-checker-sg/pkg/config"
)

const StoreName = "IHaveLah"
const StoreBaseURL = "https://ihavelah.dedenki.com"
const collectionsPath = "/api/collections"

const collectionsPageSize = 48

type Store struct {
	Name    string
	BaseURL string
}

type collectionsResponse struct {
	Rows []collectionRow `json:"rows"`
}

type collectionRow struct {
	ID         string   `json:"id"`
	Name       string   `json:"name"`
	SetName    string   `json:"setName"`
	Set        string   `json:"set"`
	Number     string   `json:"number"`
	Finish     string   `json:"finish"`
	Condition  string   `json:"condition"`
	Language   string   `json:"language"`
	Quantity   int      `json:"quantity"`
	Price      *float64 `json:"price"`
	Status     string   `json:"status"`
	ScryfallID string   `json:"scryfallId"`
	OwnerName  string   `json:"ownerName"`
}

func NewLGS() gateway.LGS {
	return Store{
		Name:    StoreName,
		BaseURL: StoreBaseURL,
	}
}

func (s Store) Search(ctx context.Context, searchStr string) ([]gateway.Card, error) {
	searchStr = strings.TrimSpace(searchStr)
	if searchStr == "" {
		return nil, fmt.Errorf("%s: empty search string", s.Name)
	}

	baseURL, err := url.Parse(s.BaseURL)
	if err != nil {
		return nil, err
	}

	pageURL := &url.URL{
		Scheme: baseURL.Scheme,
		Host:   baseURL.Host,
		Path:   "/findcards",
		RawQuery: url.Values{
			"q":     {searchStr},
			"exact": {"1"},
		}.Encode(),
	}

	apiURL := &url.URL{
		Scheme: baseURL.Scheme,
		Host:   baseURL.Host,
		Path:   collectionsPath,
		RawQuery: url.Values{
			"limit": {fmt.Sprint(collectionsPageSize)},
			"page":  {"1"},
			"count": {"0"},
			"seek":  {"1"},
			"q":     {searchStr},
			"exact": {"1"},
			"sort":  {"recent"},
		}.Encode(),
	}

	resp, err := gateway.DoOutboundGET(ctx, apiURL.String(), ihavelahOutboundOpts(pageURL), config.DedicatedSearchAttemptTimeout)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := gateway.ReadResponseBody(resp)
	if err != nil {
		return nil, err
	}

	var payload collectionsResponse
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, gateway.WrapJSONDecodeError(err, resp, body)
	}

	listingURL, err := buildFindCardsURL(baseURL, searchStr)
	if err != nil {
		return nil, err
	}

	cards := make([]gateway.Card, 0, len(payload.Rows))
	for _, row := range payload.Rows {
		card, ok := parseCollectionRow(row, listingURL)
		if !ok {
			continue
		}
		cards = append(cards, card)
	}
	return cards, nil
}

func ihavelahOutboundOpts(pageURL *url.URL) gateway.OutboundRequestOptions {
	opts := gateway.OutboundRequestOptions{
		Style:          gateway.OutboundStyleJSON,
		PageURL:        pageURL,
		Accept:         "application/json",
		SkipWebBotAuth: true,
	}
	if proxyURL, ok := util.FirstDedicatedProxyURL(); ok {
		opts.DedicatedFallbackProxyURL = proxyURL
	}
	return opts
}

func buildFindCardsURL(base *url.URL, searchStr string) (string, error) {
	findURL := &url.URL{
		Scheme: base.Scheme,
		Host:   base.Host,
		Path:   "/findcards",
		RawQuery: url.Values{
			"q":          {searchStr},
			"exact":      {"1"},
			"utm_source": {config.UtmSource},
		}.Encode(),
	}
	return findURL.String(), nil
}

func parseCollectionRow(row collectionRow, listingURL string) (gateway.Card, bool) {
	if strings.TrimSpace(row.Status) != "" && !strings.EqualFold(row.Status, "sale") {
		return gateway.Card{}, false // pragma: allowlist secret
	}
	if row.Quantity <= 0 {
		return gateway.Card{}, false // pragma: allowlist secret
	}
	if row.Price == nil || *row.Price <= 0 {
		return gateway.Card{}, false // pragma: allowlist secret
	}

	name := strings.TrimSpace(row.Name)
	if name == "" {
		return gateway.Card{}, false // pragma: allowlist secret
	}
	if setName := strings.TrimSpace(row.SetName); setName != "" {
		name = fmt.Sprintf("%s (%s)", name, setName)
	}

	img := scryfallImageURL(row.ScryfallID)
	if img == "" {
		return gateway.Card{}, false // pragma: allowlist secret
	}

	var extraInfo []string
	if owner := strings.TrimSpace(row.OwnerName); owner != "" {
		extraInfo = append(extraInfo, "Seller: "+owner)
	}

	return gateway.Card{
		Name:      name,
		Url:       listingURL,
		Img:       img,
		Price:     *row.Price,
		InStock:   true,
		IsFoil:    strings.EqualFold(strings.TrimSpace(row.Finish), "Foil"),
		Source:    StoreName,
		Quality:   util.MapQuality(row.Condition),
		ExtraInfo: extraInfo,
	}, true
}

func scryfallImageURL(scryfallID string) string {
	id := strings.TrimSpace(scryfallID)
	if len(id) < 2 {
		return ""
	}
	return fmt.Sprintf("https://cards.scryfall.io/normal/front/%s/%s/%s.jpg", id[0:1], id[1:2], id)
}