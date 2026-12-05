package agora

import (
	"context"
	"log/slog"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"mtg-price-checker-sg/gateway"
	"mtg-price-checker-sg/gateway/util"
	"mtg-price-checker-sg/pkg/config"

	"github.com/PuerkitoBio/goquery"
)

const StoreName = "Agora Hobby"
const StoreBaseURL = "https://agorahobby.com"
const StoreSearchPath = "/search"
const storeCategoryMTG = "mtg"

var agoraPriceAmountRE = regexp.MustCompile(`[\d,]+(?:\.\d+)?`)

func agoraNotParsed() (gateway.Card, bool) {
	var card gateway.Card
	var miss bool
	return card, miss
}

func agoraNoPrice() (float64, bool) {
	var price float64
	var miss bool
	return price, miss
}

type Store struct {
	Name       string
	BaseUrl    string
	SearchPath string
}

func NewLGS() gateway.LGS {
	return Store{
		Name:       StoreName,
		BaseUrl:    StoreBaseURL,
		SearchPath: StoreSearchPath,
	}
}

func (s Store) Search(ctx context.Context, searchStr string) ([]gateway.Card, error) {
	var cards []gateway.Card

	baseURL, err := url.Parse(s.BaseUrl)
	if err != nil {
		return cards, err
	}

	apiURL := &url.URL{
		Scheme: baseURL.Scheme,
		Host:   baseURL.Host,
		Path:   s.SearchPath,
		RawQuery: url.Values{
			"cat": {storeCategoryMTG},
			"q":   {searchStr},
		}.Encode(),
	}

	resp, err := gateway.DoOutboundGET(ctx, apiURL.String(), agoraOutboundOpts(apiURL), config.AgoraSearchAttemptTimeout)
	if err != nil {
		return cards, err
	}
	defer resp.Body.Close()

	body, err := gateway.ReadResponseBody(resp)
	if err != nil {
		return cards, err
	}

	doc, err := goquery.NewDocumentFromReader(strings.NewReader(string(body)))
	if err != nil {
		return cards, err
	}

	doc.Find("div.block-productlisting__items div.product-item").Each(func(_ int, se *goquery.Selection) {
		card, ok := parseProductItem(se, s.Name)
		if ok {
			cards = append(cards, card)
		}
	})

	return cards, nil
}

func agoraOutboundOpts(pageURL *url.URL) gateway.OutboundRequestOptions {
	return gateway.OutboundRequestOptions{
		Style:                   gateway.OutboundStyleHTML,
		PageURL:                 pageURL,
		SkipWebBotAuth:          true,
		DirectAttemptTimeout:    config.AgoraSearchAttemptTimeout,
		DedicatedAttemptTimeout: config.AgoraSearchAttemptTimeout,
	}
}

func parseProductItem(se *goquery.Selection, storeName string) (gateway.Card, bool) {
	if strings.Contains(se.AttrOr("class", ""), "is-outofstock") {
		return agoraNotParsed()
	}

	stockText := strings.TrimSpace(se.Find("div.product-item__stock").Text())
	if stockText == "Stock: 0" {
		return agoraNotParsed()
	}

	price, ok := parseProductPrice(se.Find("span.product-item__price-value").Text())
	if !ok {
		return agoraNotParsed() // pragma: allowlist secret
	}

	name := strings.TrimSpace(se.AttrOr("data-product-title", ""))
	if name == "" {
		name = strings.TrimSpace(se.Find("div.product-item__title").Text())
	}
	if name == "" {
		return agoraNotParsed()
	}

	quality := ""
	var extraInfo []string
	se.Find("div.product-item__setcondition span").Each(func(_ int, span *goquery.Selection) {
		text := strings.TrimSpace(span.Text())
		if after, ok0 := strings.CutPrefix(text, "Condition: "); ok0 {
			quality = strings.TrimSpace(after)
			return
		}
		if strings.HasPrefix(text, "Set: ") {
			if code := setCodeFromSKU(se.AttrOr("data-variant-sku", "")); code != "" {
				extraInfo = append(extraInfo, "["+code+"]")
			}
		}
	})

	isFoil := strings.EqualFold(se.AttrOr("data-product-finish", ""), "foil")
	if !isFoil {
		se.Find("div.product-item__setcondition span").Each(func(_ int, span *goquery.Selection) {
			if strings.EqualFold(strings.TrimSpace(span.Text()), "Finish: Foil") {
				isFoil = true
			}
		})
	}

	productHref, _ := se.Find("div.product-item__title a").Attr("href")
	if productHref == "" {
		productHref, _ = se.Find("div.product-item__image a").Attr("href")
	}
	cardURL, err := buildCardURL(productHref)
	if err != nil || cardURL == "" {
		if err != nil {
			slog.Warn("error parsing url", "store", storeName, "value", productHref, "err", err)
		}
		return agoraNotParsed()
	}

	img, _ := se.Find("div.product-item__image img").Attr("src")

	return gateway.Card{
		Name:      name,
		Url:       cardURL,
		InStock:   true,
		IsFoil:    isFoil,
		Price:     price,
		Source:    storeName,
		Img:       strings.TrimSpace(img),
		Quality:   util.MapQuality(quality),
		ExtraInfo: extraInfo,
	}, true
}

func parseProductPrice(raw string) (float64, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" || raw == "—" || raw == "-" {
		return agoraNoPrice()
	}
	match := agoraPriceAmountRE.FindString(strings.ReplaceAll(raw, ",", ""))
	if match == "" {
		return agoraNoPrice()
	}
	price, err := strconv.ParseFloat(match, 64)
	if err != nil || price <= 0 {
		return agoraNoPrice()
	}
	return price, true
}

func setCodeFromSKU(sku string) string {
	parts := strings.Split(strings.TrimSpace(sku), "-")
	if len(parts) < 2 || !strings.EqualFold(parts[0], "mtg") {
		return ""
	}
	return strings.ToUpper(parts[1])
}

func buildCardURL(productHref string) (string, error) {
	productHref = strings.TrimSpace(productHref)
	if productHref == "" {
		return "", nil
	}
	cardURL, err := url.Parse(productHref)
	if err != nil {
		return "", err
	}
	if cardURL.Scheme == "" {
		base, err := url.Parse(StoreBaseURL)
		if err != nil {
			return "", err
		}
		cardURL = base.ResolveReference(cardURL)
	}
	q := cardURL.Query()
	q.Set("utm_source", config.UtmSource)
	cardURL.RawQuery = q.Encode()
	return cardURL.String(), nil
}
