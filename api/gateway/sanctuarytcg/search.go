package sanctuarytcg

import (
	"context"

	"mtg-price-checker-sg/gateway"
)

const StoreName = "Sanctuary TCG"

// StoreBaseURL is the public Base44 storefront on sanctuarytcg.online.
const StoreBaseURL = "https://sanctuarytcg.online"

type Store struct {
	Name    string
	BaseURL string
}

func NewLGS() gateway.LGS {
	return Store{
		Name:    StoreName,
		BaseURL: StoreBaseURL,
	}
}

func (s Store) Search(ctx context.Context, searchStr string) ([]gateway.Card, error) {
	return searchBase44Listings(ctx, searchStr)
}