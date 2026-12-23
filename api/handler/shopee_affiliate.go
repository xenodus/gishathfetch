package handler

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"mtg-price-checker-sg/pkg/config"
	"mtg-price-checker-sg/pkg/shopeeaffiliate"

	"github.com/aws/aws-lambda-go/events"
)

type shopeeAffiliateService interface {
	ListProductOffers(context.Context, shopeeaffiliate.ProductOfferQuery) (shopeeaffiliate.ProductOfferList, error)
	ListShopOffers(context.Context, shopeeaffiliate.ShopOfferQuery) (shopeeaffiliate.ShopOfferList, error)
	GenerateShortLink(context.Context, shopeeaffiliate.GenerateShortLinkInput) (string, error)
}

var newShopeeAffiliateClient = func() (shopeeAffiliateService, error) {
	return shopeeaffiliate.NewFromConfig()
}

// ShopeeProductOffers proxies productOfferV2 for a shop or keyword.
// GET /shopee/product-offers?shopId=&keyword=&page=&limit=&sortType=&itemId=
func ShopeeProductOffers(ctx context.Context, request events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	return shopeeAffiliateGET(ctx, request, func(ctx context.Context, svc shopeeAffiliateService, params map[string]string) (any, error) {
		q := shopeeaffiliate.ProductOfferQuery{
			ShopID:   parseInt64Param(params, "shopId"),
			ItemID:   parseInt64Param(params, "itemId"),
			Keyword:  strings.TrimSpace(params["keyword"]),
			Page:     parseIntParam(params, "page"),
			Limit:    parseIntParam(params, "limit"),
			SortType: parseIntParam(params, "sortType"),
			ListType: parseIntParam(params, "listType"),
			MatchID:  parseInt64Param(params, "matchId"),
		}
		if q.ShopID <= 0 && q.ItemID <= 0 && q.Keyword == "" {
			return nil, shopeeBadRequest("shopId, itemId, or keyword is required")
		}
		return svc.ListProductOffers(ctx, q)
	})
}

// ShopeeShopOffers proxies shopOfferV2.
// GET /shopee/shop-offers?shopId=&keyword=&page=&limit=
func ShopeeShopOffers(ctx context.Context, request events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	return shopeeAffiliateGET(ctx, request, func(ctx context.Context, svc shopeeAffiliateService, params map[string]string) (any, error) {
		q := shopeeaffiliate.ShopOfferQuery{
			ShopID:  parseInt64Param(params, "shopId"),
			Keyword: strings.TrimSpace(params["keyword"]),
			Page:    parseIntParam(params, "page"),
			Limit:   parseIntParam(params, "limit"),
		}
		return svc.ListShopOffers(ctx, q)
	})
}

// ShopeeShortLink proxies generateShortLink.
// GET /shopee/short-link?url=https://shopee.sg/...&subId=optional (repeat subId up to 5 times)
func ShopeeShortLink(ctx context.Context, request events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	return shopeeAffiliateGET(ctx, request, func(ctx context.Context, svc shopeeAffiliateService, params map[string]string) (any, error) {
		originURL := strings.TrimSpace(params["url"])
		if originURL == "" {
			return nil, shopeeBadRequest("url is required")
		}
		if _, err := url.Parse(originURL); err != nil || !strings.Contains(strings.ToLower(originURL), "shopee") {
			return nil, shopeeBadRequest("url must be a Shopee link")
		}
		subIDs := collectSubIDs(params)
		link, err := svc.GenerateShortLink(ctx, shopeeaffiliate.GenerateShortLinkInput{
			OriginURL: originURL,
			SubIDs:    subIDs,
		})
		if err != nil {
			return nil, err
		}
		return map[string]string{"shortLink": link}, nil
	})
}

type shopeeHandlerErr struct {
	status  int
	message string
}

func (e shopeeHandlerErr) Error() string {
	return e.message
}

func shopeeBadRequest(message string) error {
	return shopeeHandlerErr{status: http.StatusBadRequest, message: message}
}

type shopeeAffiliateHandler func(context.Context, shopeeAffiliateService, map[string]string) (any, error)

func shopeeAffiliateGET(
	ctx context.Context,
	request events.APIGatewayProxyRequest,
	run shopeeAffiliateHandler,
) (events.APIGatewayProxyResponse, error) {
	var apiRes events.APIGatewayProxyResponse
	origin := request.Headers["origin"]

	if request.HTTPMethod == "OPTIONS" {
		return optionsResponse(origin)
	}
	if request.HTTPMethod != http.MethodGet {
		return errorResponse(apiRes, origin, "method not allowed", http.StatusMethodNotAllowed)
	}

	if res, ok := enforceOriginVerify(apiRes, origin, request.Headers); !ok {
		return res, nil
	}
	if res, ok := enforceSession(apiRes, origin, request.Headers); !ok {
		return res, nil
	}

	if !config.ShopeeAffiliateConfigured() {
		return errorResponse(apiRes, origin, "shopee affiliate not configured", http.StatusServiceUnavailable)
	}

	svc, err := newShopeeAffiliateClient()
	if err != nil {
		return errorResponse(apiRes, origin, "shopee affiliate unavailable", http.StatusServiceUnavailable)
	}

	payload, err := run(ctx, svc, request.QueryStringParameters)
	if err != nil {
		var clientErr shopeeHandlerErr
		if ok := errorAsShopeeHandlerErr(err, &clientErr); ok {
			return errorResponse(apiRes, origin, clientErr.message, clientErr.status)
		}
		return errorResponse(apiRes, origin, "shopee affiliate request failed", http.StatusBadGateway)
	}

	return jsonResponse(apiRes, origin, http.StatusOK, payload)
}

func errorAsShopeeHandlerErr(err error, target *shopeeHandlerErr) (ok bool) {
	if err == nil {
		return
	}
	if he, matched := err.(shopeeHandlerErr); matched {
		*target = he
		ok = true
	}
	return
}

func parseIntParam(params map[string]string, key string) int {
	raw := strings.TrimSpace(params[key])
	if raw == "" {
		return 0
	}
	v, err := strconv.Atoi(raw)
	if err != nil {
		return 0
	}
	return v
}

func parseInt64Param(params map[string]string, key string) int64 {
	raw := strings.TrimSpace(params[key])
	if raw == "" {
		return 0
	}
	v, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return 0
	}
	return v
}

func collectSubIDs(params map[string]string) []string {
	if multi := params["subId"]; multi != "" {
		return []string{multi}
	}
	// API Gateway may pass repeated keys; Lambda map keeps one value — callers can use comma-separated subIds.
	if raw := strings.TrimSpace(params["subIds"]); raw != "" {
		parts := strings.Split(raw, ",")
		out := make([]string, 0, len(parts))
		for _, p := range parts {
			if s := strings.TrimSpace(p); s != "" {
				out = append(out, s)
			}
		}
		return out
	}
	return nil
}