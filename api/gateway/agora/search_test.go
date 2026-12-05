package agora

import (
	"context"
	"strings"
	"testing"

	"mtg-price-checker-sg/gateway"
	"mtg-price-checker-sg/gateway/gatewaytest"

	"github.com/PuerkitoBio/goquery"
	"github.com/stretchr/testify/require"
)

func Test_ParseProductItemSkipsOutOfStock(t *testing.T) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(outOfStockProductItemHTML))
	require.NoError(t, err)

	card, ok := parseProductItem(doc.Find("div.product-item").First(), StoreName)
	require.False(t, ok)
	require.Empty(t, card.Name)
}

func Test_ParseProductItemKeepsInStock(t *testing.T) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(inStockProductItemHTML))
	require.NoError(t, err)

	card, ok := parseProductItem(doc.Find("div.product-item").First(), StoreName)
	require.True(t, ok)
	require.Equal(t, "Island", card.Name)
	require.True(t, card.InStock)
	require.True(t, card.IsFoil)
	require.Equal(t, 0.5, card.Price)
	require.Equal(t, "[FRA]", card.ExtraInfo[0])
	require.Contains(t, card.Url, "utm_source=")
	require.Contains(t, card.Url, "/mtg/sets/fra/385-en-foil")
}

func Test_ParseProductPrice(t *testing.T) {
	price, ok := parseProductPrice("SGD\u00a00.50")
	require.True(t, ok)
	require.Equal(t, 0.5, price)

	parsed, ok := parseProductPrice("—")
	require.Zero(t, parsed)
	require.NotEqual(t, ok, true)
}

func Test_Search(t *testing.T) {
	skipLiveAgoraSearchUnlessDedicatedProxy(t)

	s := NewLGS()
	result, err := s.Search(context.Background(), "Island")
	gatewaytest.RequireSearchOrProbe(t, err, result, gatewaytest.CardExpect{
		URLContains:    StoreBaseURL + "/mtg/",
		RequireInStock: true,
	}, func(t *testing.T, ctx context.Context) {
		gatewaytest.RequireAgoraSearchStructure(t, ctx, StoreBaseURL, StoreSearchPath, storeCategoryMTG, "Island")
	})
}

func Test_Search_FiltersMTGCategory(t *testing.T) {
	skipLiveAgoraSearchUnlessDedicatedProxy(t)

	s := NewLGS()
	result, err := s.Search(context.Background(), "Bulbasaur")
	require.NoError(t, err)

	for _, card := range result {
		require.True(t, card.InStock, "gateway should only return in-stock listings")
		require.Contains(t, card.Url, "/mtg/",
			"Agora product links should stay scoped to MTG inventory")
		lower := strings.ToLower(card.Name)
		require.NotContains(t, lower, "pokemon",
			"Pokemon inventory should not appear when cat=mtg is set")
		require.NotContains(t, lower, "holofoil",
			"Pokemon condition labels should not appear when cat=mtg is set")
	}
}

func skipLiveAgoraSearchUnlessDedicatedProxy(t *testing.T) {
	t.Helper()
	if gateway.DedicatedProxiesEnabled() {
		return
	}
	t.Skip("dedicated proxy env must be enabled to run live Agora search checks (direct egress is blocked by Cloudflare)")
}