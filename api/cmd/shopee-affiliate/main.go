// Command shopee-affiliate exercises the Shopee Affiliate Open API from the shell.
//
// Set SHOPEE_AFFILIATE_APP_ID and SHOPEE_AFFILIATE_SECRET (see docs/shopee-affiliate-open-api.md).
//
// Usage:
//
//	go run ./cmd/shopee-affiliate product-offers -shop 68475578 -limit 5
//	go run ./cmd/shopee-affiliate short-link -url 'https://shopee.sg/...'
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"mtg-price-checker-sg/pkg/shopeeaffiliate"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(1)
	}

	client, err := shopeeaffiliate.NewFromConfig()
	if err != nil {
		fatal(err)
	}

	ctx := context.Background()
	switch os.Args[1] {
	case "product-offers":
		fs := flag.NewFlagSet("product-offers", flag.ExitOnError)
		shopID := fs.Int64("shop", 0, "shop id")
		keyword := fs.String("keyword", "", "search keyword")
		page := fs.Int("page", 1, "page")
		limit := fs.Int("limit", 10, "page size")
		_ = fs.Parse(os.Args[2:])
		out, err := client.ListProductOffers(ctx, shopeeaffiliate.ProductOfferQuery{
			ShopID:  *shopID,
			Keyword: *keyword,
			Page:    *page,
			Limit:   *limit,
		})
		fatal(err)
		printJSON(out)
	case "shop-offers":
		fs := flag.NewFlagSet("shop-offers", flag.ExitOnError)
		shopID := fs.Int64("shop", 0, "shop id")
		keyword := fs.String("keyword", "", "search keyword")
		page := fs.Int("page", 1, "page")
		limit := fs.Int("limit", 10, "page size")
		_ = fs.Parse(os.Args[2:])
		out, err := client.ListShopOffers(ctx, shopeeaffiliate.ShopOfferQuery{
			ShopID:  *shopID,
			Keyword: *keyword,
			Page:    *page,
			Limit:   *limit,
		})
		fatal(err)
		printJSON(out)
	case "short-link":
		fs := flag.NewFlagSet("short-link", flag.ExitOnError)
		url := fs.String("url", "", "origin Shopee URL")
		_ = fs.Parse(os.Args[2:])
		link, err := client.GenerateShortLink(ctx, shopeeaffiliate.GenerateShortLinkInput{OriginURL: *url})
		fatal(err)
		printJSON(map[string]string{"shortLink": link})
	default:
		usage()
		os.Exit(1)
	}
}

func printJSON(v any) {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	_ = enc.Encode(v)
}

func fatal(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprintf(os.Stderr, `Shopee Affiliate Open API helper (Singapore).

  product-offers  -shop <id> [-keyword k] [-page n] [-limit n]
  shop-offers     [-shop <id>] [-keyword k]
  short-link      -url <shopee url>

Environment: SHOPEE_AFFILIATE_APP_ID, SHOPEE_AFFILIATE_SECRET
Optional: SHOPEE_AFFILIATE_GRAPHQL_URL (default SG GraphQL endpoint)
`)
}