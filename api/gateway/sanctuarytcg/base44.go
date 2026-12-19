package sanctuarytcg

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"regexp"
	"strings"

	"mtg-price-checker-sg/gateway"
	"mtg-price-checker-sg/gateway/util"
	"mtg-price-checker-sg/pkg/config"
)

const (
	base44ServerURL = "https://base44.app"
	base44AppID     = "6b19185a1bf2ae026587dbf8"
	listingLimit    = 25
)

type listing struct {
	ID               string   `json:"id"`
	Name             string   `json:"name"`
	SetName          string   `json:"set_name"`
	SetCode          string   `json:"set_code"`
	CollectorNumber  string   `json:"collector_number"`
	Condition        string   `json:"condition"`
	Finish           string   `json:"finish"`
	Quantity         float64  `json:"quantity"`
	USDPrice         float64  `json:"usd_price"`
	PriceOverrideSGD *float64 `json:"price_override_sgd"`
	ImageURL         string   `json:"image_url"`
	IsListed         bool     `json:"is_listed"`
}

type storeSettings struct {
	USDSGDRate    float64 `json:"usd_sgd_rate"`
	MarkupPercent float64 `json:"markup_percent"`
}

func base44OutboundOpts() gateway.OutboundRequestOptions {
	opts := gateway.OutboundRequestOptions{Style: gateway.OutboundStyleJSON}
	if proxyURL, ok := util.FirstDedicatedProxyURL(); ok {
		opts.DedicatedFallbackProxyURL = proxyURL
	}
	return opts
}

func searchBase44Listings(ctx context.Context, searchStr string) ([]gateway.Card, error) {
	searchStr = strings.TrimSpace(searchStr)
	if searchStr == "" {
		return nil, fmt.Errorf("%s: empty search string", StoreName)
	}

	settings, err := fetchStoreSettings(ctx)
	if err != nil {
		return nil, err
	}

	items, err := fetchListings(ctx, searchStr)
	if err != nil {
		return nil, err
	}
	if len(items) == 0 {
		return nil, nil
	}

	cards := make([]gateway.Card, 0, len(items))
	for _, item := range items {
		if card, ok := mapListing(item, settings); ok {
			cards = append(cards, card)
		}
	}
	return cards, nil
}

func fetchListings(ctx context.Context, searchStr string) ([]listing, error) {
	filter := map[string]any{
		"name": map[string]any{
			"$regex":   regexp.QuoteMeta(searchStr),
			"$options": "i",
		},
		"is_listed": true,
		"quantity":  map[string]any{"$gt": 0},
	}
	filterJSON, err := json.Marshal(filter)
	if err != nil {
		return nil, err
	}

	apiURL := &url.URL{
		Scheme: "https",
		Host:   strings.TrimPrefix(base44ServerURL, "https://"),
		Path:   "/api/apps/" + base44AppID + "/entities/Listing",
		RawQuery: url.Values{
			"q":     {string(filterJSON)},
			"limit": {fmt.Sprint(listingLimit)},
			"sort":  {"name"},
		}.Encode(),
	}

	resp, err := gateway.DoOutboundGET(ctx, apiURL.String(), base44OutboundOpts(), config.DedicatedSearchAttemptTimeout)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return nil, fmt.Errorf("%s", gateway.FormatUnexpectedHTTPStatus(StoreName, resp, body))
	}

	var items []listing
	if err := json.Unmarshal(body, &items); err != nil {
		return nil, gateway.WrapJSONDecodeError(err, resp, body)
	}
	return items, nil
}

func fetchStoreSettings(ctx context.Context) (storeSettings, error) {
	apiURL := base44ServerURL + "/api/apps/" + base44AppID + "/entities/StoreSettings?limit=1"

	resp, err := gateway.DoOutboundGET(ctx, apiURL, base44OutboundOpts(), config.DedicatedSearchAttemptTimeout)
	if err != nil {
		return storeSettings{}, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return storeSettings{}, err
	}
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return storeSettings{}, fmt.Errorf("%s", gateway.FormatUnexpectedHTTPStatus(StoreName, resp, body))
	}

	var rows []storeSettings
	if err := json.Unmarshal(body, &rows); err != nil {
		return storeSettings{}, gateway.WrapJSONDecodeError(err, resp, body)
	}
	if len(rows) == 0 || rows[0].USDSGDRate <= 0 {
		return storeSettings{}, fmt.Errorf("%s: missing StoreSettings usd_sgd_rate", StoreName)
	}
	return rows[0], nil
}

func listingPriceSGD(item listing, settings storeSettings) (float64, bool) {
	if item.PriceOverrideSGD != nil && *item.PriceOverrideSGD > 0 {
		return *item.PriceOverrideSGD, true
	}
	if item.USDPrice <= 0 {
		return 0, false // pragma: allowlist secret
	}
	mult := 1 + settings.MarkupPercent/100
	price := item.USDPrice * settings.USDSGDRate * mult
	return math.Round(price*100) / 100, true
}

func mapListing(item listing, settings storeSettings) (gateway.Card, bool) {
	name := strings.TrimSpace(item.Name)
	itemID := strings.TrimSpace(item.ID)
	if name == "" || itemID == "" {
		return gateway.Card{}, false // pragma: allowlist secret
	}
	if !item.IsListed || item.Quantity <= 0 {
		return gateway.Card{}, false // pragma: allowlist secret
	}

	price, ok := listingPriceSGD(item, settings)
	if !ok || price <= 0 {
		return gateway.Card{}, false // pragma: allowlist secret
	}

	setName := strings.TrimSpace(item.SetName)
	productTitle := name
	if setName != "" {
		productTitle = fmt.Sprintf("%s [%s]", name, setName)
	}
	qualityLabel := util.MapQuality(strings.TrimSpace(item.Condition))
	displayName := productTitle
	if qualityLabel != "" {
		displayName = strings.TrimSpace(productTitle + " - " + qualityLabel)
	}

	cardURL, err := buildCardPageURL(StoreBaseURL, itemID)
	if err != nil {
		return gateway.Card{}, false // pragma: allowlist secret
	}

	finish := strings.ToLower(strings.TrimSpace(item.Finish))
	isFoil := finish == "foil"

	img := strings.TrimSpace(item.ImageURL)
	if img == "" {
		img = fmt.Sprintf("https://placehold.co/304x424?text=%s", url.QueryEscape(name))
	}

	var extraInfo []string
	if label := finishExtraInfoLabel(finish); label != "" {
		extraInfo = []string{label}
	}

	return gateway.Card{
		Name:      displayName,
		Url:       cardURL,
		Img:       img,
		Price:     price,
		InStock:   true,
		IsFoil:    isFoil,
		Source:    StoreName,
		Quality:   qualityLabel,
		ExtraInfo: extraInfo,
	}, true
}

func finishExtraInfoLabel(finish string) string {
	switch finish {
	case "", "nonfoil", "foil":
		return ""
	case "etched":
		return "[Etched]"
	default:
		return fmt.Sprintf("[%s]", strings.TrimSpace(finish))
	}
}

func buildCardPageURL(baseURL, itemID string) (string, error) {
	u, err := url.Parse(strings.TrimRight(baseURL, "/") + "/cards/" + itemID)
	if err != nil {
		return "", err
	}
	q := u.Query()
	q.Set("utm_source", config.UtmSource)
	u.RawQuery = q.Encode()
	return u.String(), nil
}