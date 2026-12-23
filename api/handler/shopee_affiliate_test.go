package handler

import (
	"context"
	"net/http"
	"os"
	"testing"

	"mtg-price-checker-sg/pkg/config"
	"mtg-price-checker-sg/pkg/shopeeaffiliate"

	"github.com/aws/aws-lambda-go/events"
	"github.com/stretchr/testify/require"
)

type mockShopeeAffiliate struct {
	productOffers shopeeaffiliate.ProductOfferList
	shopOffers    shopeeaffiliate.ShopOfferList
	shortLink     string
	err           error
}

func (m *mockShopeeAffiliate) ListProductOffers(context.Context, shopeeaffiliate.ProductOfferQuery) (shopeeaffiliate.ProductOfferList, error) {
	if m.err != nil {
		return shopeeaffiliate.ProductOfferList{}, m.err
	}
	return m.productOffers, nil
}

func (m *mockShopeeAffiliate) ListShopOffers(context.Context, shopeeaffiliate.ShopOfferQuery) (shopeeaffiliate.ShopOfferList, error) {
	if m.err != nil {
		return shopeeaffiliate.ShopOfferList{}, m.err
	}
	return m.shopOffers, nil
}

func (m *mockShopeeAffiliate) GenerateShortLink(context.Context, shopeeaffiliate.GenerateShortLinkInput) (string, error) {
	if m.err != nil {
		return "", m.err
	}
	return m.shortLink, nil
}

func Test_ShopeeProductOffers_RequiresFilter(t *testing.T) {
	t.Setenv(config.ShopeeAffiliateAppIDEnv, "app")
	t.Setenv(config.ShopeeAffiliateSecretEnv, "secret")
	newShopeeAffiliateClient = func() (shopeeAffiliateService, error) {
		return &mockShopeeAffiliate{}, nil
	}
	t.Cleanup(func() {
		newShopeeAffiliateClient = func() (shopeeAffiliateService, error) {
			return shopeeaffiliate.NewFromConfig()
		}
	})

	res, err := ShopeeProductOffers(context.Background(), events.APIGatewayProxyRequest{
		HTTPMethod: http.MethodGet,
	})
	require.NoError(t, err)
	require.Equal(t, http.StatusBadRequest, res.StatusCode)
	require.Contains(t, res.Body, "shopId, itemId, or keyword is required")
}

func Test_ShopeeProductOffers_ReturnsOffers(t *testing.T) {
	t.Setenv(config.ShopeeAffiliateAppIDEnv, "app")
	t.Setenv(config.ShopeeAffiliateSecretEnv, "secret")
	newShopeeAffiliateClient = func() (shopeeAffiliateService, error) {
		return &mockShopeeAffiliate{
			productOffers: shopeeaffiliate.ProductOfferList{
				Nodes: []shopeeaffiliate.ProductOffer{
					{ItemID: 1, ProductName: "Test", OfferLink: "https://shope.ee/abc"},
				},
				PageInfo: shopeeaffiliate.PageInfo{Page: 1, Limit: 20},
			},
		}, nil
	}
	t.Cleanup(func() {
		newShopeeAffiliateClient = func() (shopeeAffiliateService, error) {
			return shopeeaffiliate.NewFromConfig()
		}
	})

	res, err := ShopeeProductOffers(context.Background(), events.APIGatewayProxyRequest{
		HTTPMethod:            http.MethodGet,
		QueryStringParameters: map[string]string{"shopId": "99"},
	})
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, res.StatusCode)
	require.Contains(t, res.Body, "Test")
	require.Contains(t, res.Body, "shope.ee")
}

func Test_ShopeeAffiliate_NotConfigured(t *testing.T) {
	require.NoError(t, os.Unsetenv(config.ShopeeAffiliateAppIDEnv))
	require.NoError(t, os.Unsetenv(config.ShopeeAffiliateSecretEnv))

	res, err := ShopeeShortLink(context.Background(), events.APIGatewayProxyRequest{
		HTTPMethod:            http.MethodGet,
		QueryStringParameters: map[string]string{"url": "https://shopee.sg/x"},
	})
	require.NoError(t, err)
	require.Equal(t, http.StatusServiceUnavailable, res.StatusCode)
}