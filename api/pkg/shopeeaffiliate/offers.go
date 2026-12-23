package shopeeaffiliate

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
)

// ProductOfferQuery filters productOfferV2. All fields are optional except pagination defaults.
type ProductOfferQuery struct {
	ShopID   int64
	ItemID   int64
	Keyword  string
	Page     int
	Limit    int
	SortType int
	ListType int
	MatchID  int64
}

// ShopOfferQuery filters shopOfferV2.
type ShopOfferQuery struct {
	ShopID  int64
	Keyword string
	Page    int
	Limit   int
}

// GenerateShortLinkInput is the generateShortLink mutation input.
type GenerateShortLinkInput struct {
	OriginURL string
	SubIDs    []string
}

// ListProductOffers returns affiliate product offers for a shop, keyword, or item.
func (c *Client) ListProductOffers(ctx context.Context, q ProductOfferQuery) (ProductOfferList, error) {
	page, limit := normalizePageLimit(q.Page, q.Limit)
	query := buildProductOfferV2Query(ProductOfferQuery{
		ShopID:   q.ShopID,
		ItemID:   q.ItemID,
		Keyword:  q.Keyword,
		Page:     page,
		Limit:    limit,
		SortType: q.SortType,
		ListType: q.ListType,
		MatchID:  q.MatchID,
	})

	var data struct {
		ProductOfferV2 ProductOfferList `json:"productOfferV2"`
	}
	if err := c.PostGraphQL(ctx, query, &data); err != nil {
		return ProductOfferList{}, err
	}
	return data.ProductOfferV2, nil
}

// ListShopOffers returns affiliate shop offers.
func (c *Client) ListShopOffers(ctx context.Context, q ShopOfferQuery) (ShopOfferList, error) {
	page, limit := normalizePageLimit(q.Page, q.Limit)
	query := buildShopOfferV2Query(ShopOfferQuery{
		ShopID:  q.ShopID,
		Keyword: q.Keyword,
		Page:    page,
		Limit:   limit,
	})

	var data struct {
		ShopOfferV2 ShopOfferList `json:"shopOfferV2"`
	}
	if err := c.PostGraphQL(ctx, query, &data); err != nil {
		return ShopOfferList{}, err
	}
	return data.ShopOfferV2, nil
}

// GenerateShortLink turns a normal Shopee URL into your tracked affiliate short link.
func (c *Client) GenerateShortLink(ctx context.Context, in GenerateShortLinkInput) (string, error) {
	origin := strings.TrimSpace(in.OriginURL)
	if origin == "" {
		return "", fmt.Errorf("shopee affiliate: origin url is required")
	}
	query := buildGenerateShortLinkMutation(origin, in.SubIDs)

	var data struct {
		GenerateShortLink ShortLinkResult `json:"generateShortLink"`
	}
	if err := c.PostGraphQL(ctx, query, &data); err != nil {
		return "", err
	}
	link := strings.TrimSpace(data.GenerateShortLink.ShortLink)
	if link == "" {
		return "", fmt.Errorf("shopee affiliate: empty short link")
	}
	return link, nil
}

func normalizePageLimit(page, limit int) (int, int) {
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 20
	}
	if limit > 50 {
		limit = 50
	}
	return page, limit
}

func graphQLString(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}

func buildProductOfferV2Query(q ProductOfferQuery) string {
	var args []string
	if q.ShopID > 0 {
		args = append(args, fmt.Sprintf("shopId: %d", q.ShopID))
	}
	if q.ItemID > 0 {
		args = append(args, fmt.Sprintf("itemId: %d", q.ItemID))
	}
	if strings.TrimSpace(q.Keyword) != "" {
		args = append(args, fmt.Sprintf("keyword: %s", graphQLString(strings.TrimSpace(q.Keyword))))
	}
	if q.ListType > 0 {
		args = append(args, fmt.Sprintf("listType: %d", q.ListType))
	}
	if q.MatchID > 0 {
		args = append(args, fmt.Sprintf("matchId: %d", q.MatchID))
	}
	if q.SortType > 0 {
		args = append(args, fmt.Sprintf("sortType: %d", q.SortType))
	}
	args = append(args, fmt.Sprintf("page: %d", q.Page))
	args = append(args, fmt.Sprintf("limit: %d", q.Limit))

	return fmt.Sprintf(`{
  productOfferV2(%s) {
    nodes {
      itemId shopId productName shopName imageUrl priceMin priceMax commissionRate sales productLink offerLink
    }
    pageInfo { page limit hasNextPage }
  }
}`, strings.Join(args, ", "))
}

func buildShopOfferV2Query(q ShopOfferQuery) string {
	var args []string
	if q.ShopID > 0 {
		args = append(args, fmt.Sprintf("shopId: %d", q.ShopID))
	}
	if strings.TrimSpace(q.Keyword) != "" {
		args = append(args, fmt.Sprintf("keyword: %s", graphQLString(strings.TrimSpace(q.Keyword))))
	}
	args = append(args, fmt.Sprintf("page: %d", q.Page))
	args = append(args, fmt.Sprintf("limit: %d", q.Limit))

	return fmt.Sprintf(`{
  shopOfferV2(%s) {
    nodes {
      shopId shopName imageUrl commissionRate originalLink offerLink ratingStar
    }
    pageInfo { page limit hasNextPage }
  }
}`, strings.Join(args, ", "))
}

func buildGenerateShortLinkMutation(originURL string, subIDs []string) string {
	var subPart string
	if len(subIDs) > 0 {
		if len(subIDs) > 5 {
			subIDs = subIDs[:5]
		}
		parts := make([]string, len(subIDs))
		for i, id := range subIDs {
			parts[i] = graphQLString(strings.TrimSpace(id))
		}
		subPart = fmt.Sprintf(", subIds: [%s]", strings.Join(parts, ", "))
	}
	return fmt.Sprintf(`mutation {
  generateShortLink(input: { originUrl: %s%s }) {
    shortLink
  }
}`, graphQLString(originURL), subPart)
}