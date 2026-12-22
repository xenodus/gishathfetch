package ihavelah

import (
	"context"
	"encoding/json"
	"testing"

	"mtg-price-checker-sg/gateway"
	"mtg-price-checker-sg/gateway/gatewaytest"

	"github.com/stretchr/testify/require"
)

func Test_parseCollectionRow_skipsUnpriced(t *testing.T) {
	_, ok := parseCollectionRow(collectionRow{
		Name:     "Sol Ring",
		SetName:  "Fallout",
		Quantity: 1,
		Status:   "sale",
		Price:    nil,
		Finish:   "Nonfoil",
	}, "https://example.com")
	require.False(t, ok) // pragma: allowlist secret

	zero := 0.0
	_, ok = parseCollectionRow(collectionRow{
		Name:     "Sol Ring",
		Quantity: 1,
		Status:   "sale",
		Price:    &zero,
	}, "https://example.com")
	require.False(t, ok) // pragma: allowlist secret
}

func Test_parseCollectionRow_pricedListing(t *testing.T) {
	price := 9.0
	card, ok := parseCollectionRow(collectionRow{
		Name:       "Sol Ring",
		SetName:    "Fallout",
		Quantity:   1,
		Status:     "sale",
		Price:      &price,
		Finish:     "Foil",
		Condition:  "Near Mint",
		ScryfallID: "e675f7e2-5c9f-4912-8fdd-daaeda284a3d",
		OwnerName:  "Xuan",
	}, "https://ihavelah.dedenki.com/findcards?q=Sol+Ring&exact=1")
	require.True(t, ok)
	require.Equal(t, "Sol Ring (Fallout)", card.Name)
	require.InDelta(t, 9, card.Price, 0.001)
	require.True(t, card.IsFoil)
	require.Equal(t, "Near Mint", card.Quality)
	require.Equal(t, StoreName, card.Source)
	require.Equal(t, []string{"Seller: Xuan"}, card.ExtraInfo)
	require.Contains(t, card.Img, "cards.scryfall.io")
}

func Test_scryfallImageURL(t *testing.T) {
	require.Equal(t,
		"https://cards.scryfall.io/normal/front/e/6/e675f7e2-5c9f-4912-8fdd-daaeda284a3d.jpg",
		scryfallImageURL("e675f7e2-5c9f-4912-8fdd-daaeda284a3d"),
	)
}

func Test_parseCollectionsResponse_fixture(t *testing.T) {
	const fixture = `{
	  "rows": [
	    {"name":"Sol Ring","setName":"Fallout","quantity":1,"status":"sale","price":null,"finish":"Foil"},
	    {"name":"Sol Ring","setName":"Commander Masters","quantity":1,"status":"sale","price":12.5,"finish":"Nonfoil",
	     "condition":"Near Mint","scryfallId":"e675f7e2-5c9f-4912-8fdd-daaeda284a3d","ownerName":"Ada"}
	  ]
	}`
	var payload collectionsResponse
	require.NoError(t, json.Unmarshal([]byte(fixture), &payload))

	listingURL := StoreBaseURL + "/findcards?q=Sol+Ring&exact=1"
	cards := make([]gateway.Card, 0, len(payload.Rows))
	for _, row := range payload.Rows {
		if card, ok := parseCollectionRow(row, listingURL); ok {
			cards = append(cards, card)
		}
	}
	require.Len(t, cards, 1)
	require.InDelta(t, 12.5, cards[0].Price, 0.001)
	require.False(t, cards[0].IsFoil) // pragma: allowlist secret
}

func Test_Search(t *testing.T) {
	s := NewLGS()
	result, err := s.Search(context.Background(), "Sol Ring")
	gatewaytest.RequireSearchOrProbe(t, err, result, gatewaytest.CardExpect{
		URLContains:    StoreBaseURL + "/findcards",
		Source:         StoreName,
		RequireInStock: true,
	}, func(t *testing.T, ctx context.Context) {
		gatewaytest.RequireIHaveLahCollectionsStructure(t, ctx, StoreBaseURL, "Sol Ring")
	})
}