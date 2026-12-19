package sanctuarytcg

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func Test_listingPriceSGD_override(t *testing.T) {
	override := 12.5
	price, ok := listingPriceSGD(listing{USDPrice: 99, PriceOverrideSGD: &override}, storeSettings{USDSGDRate: 1.35})
	require.True(t, ok)
	require.Equal(t, 12.5, price)
}

func Test_listingPriceSGD_fromUSD(t *testing.T) {
	price, ok := listingPriceSGD(
		listing{USDPrice: 44.37},
		storeSettings{USDSGDRate: 1.35, MarkupPercent: 0},
	)
	require.True(t, ok)
	require.Equal(t, 59.9, price)
}

func Test_mapListing_includesFinishInExtraInfo(t *testing.T) {
	card, ok := mapListing(listing{
		ID:       "6b26b797674a03b2969a89b7",
		Name:     "Sol Ring",
		SetName:  "The Zeta Set",
		Condition: "NM",
		Finish:   "etched",
		Quantity: 1,
		USDPrice: 10.65,
		IsListed: true,
		ImageURL: "https://example.com/sol.jpg",
	}, storeSettings{USDSGDRate: 1.35})
	require.True(t, ok)
	require.Equal(t, []string{"[Etched]"}, card.ExtraInfo)
	require.False(t, card.IsFoil) // pragma: allowlist secret
	require.Contains(t, card.Url, "sanctuarytcg.online/cards/6b26b797674a03b2969a89b7")
	require.Equal(t, 14.38, card.Price)
}

func Test_buildCardPageURL(t *testing.T) {
	got, err := buildCardPageURL("https://sanctuarytcg.online", "6b23cfbaeec7cc82009a3e56")
	require.NoError(t, err)
	require.Contains(t, got, "https://sanctuarytcg.online/cards/6b23cfbaeec7cc82009a3e56")
	require.Contains(t, got, "utm_source=")
}