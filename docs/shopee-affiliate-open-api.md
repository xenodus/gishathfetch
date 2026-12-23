# Shopee Affiliate Open API (Singapore)

Gishath Fetch can call the official [Shopee Affiliate Open API](https://help.shopee.sg/portal/10/article/191702-API-Access) server-side so your **App ID** and **secret** never reach the browser. Credentials come from [affiliate.shopee.sg](https://affiliate.shopee.sg) → **Open API** (request access via Help Center if the page is empty).

## Environment variables

Set these on the search Lambda (`mtg-price-scrapper`) when you want the HTTP routes enabled:

| Variable | Required | Description |
|----------|----------|-------------|
| `SHOPEE_AFFILIATE_APP_ID` | Yes | App ID from the Open API page |
| `SHOPEE_AFFILIATE_SECRET` | Yes | Secret from the Open API page |
| `SHOPEE_AFFILIATE_GRAPHQL_URL` | No | Default: `https://open-api.affiliate.shopee.sg/graphql` |

## HTTP routes

Same abuse-mitigation as `/search`: **origin verify** and **session cookie** when those env vars are configured.

| Method | Path | Purpose |
|--------|------|---------|
| `GET` | `/shopee/product-offers` | `productOfferV2` — commission-eligible products (not full shop catalog) |
| `GET` | `/shopee/shop-offers` | `shopOfferV2` — shops in the affiliate program |
| `GET` | `/shopee/short-link` | `generateShortLink` — affiliate short URL for any Shopee link |

### Product offers for a shop

```http
GET /shopee/product-offers?shopId=68475578&page=1&limit=20&sortType=2
```

Query parameters: `shopId`, `itemId`, `keyword`, `page`, `limit` (max 50), `sortType`, `listType`, `matchId` (see Shopee’s `productOfferV2` docs).

Each node includes `offerLink` (affiliate) and `productLink` (canonical).

### Short link

```http
GET /shopee/short-link?url=https%3A%2F%2Fshopee.sg%2Fproduct%2F68475578%2F27971600849&subIds=track1,track2
```

Response: `{ "shortLink": "https://shope.ee/..." }`.

## API Gateway

Expose `GET` + `OPTIONS` for the three paths above on the same API as `/search` and `/session`.

## Local CLI

From `api/` with credentials in the environment:

```bash
export SHOPEE_AFFILIATE_APP_ID=...
export SHOPEE_AFFILIATE_SECRET=...
go run ./cmd/shopee-affiliate product-offers -shop 68475578 -limit 5
go run ./cmd/shopee-affiliate short-link -url 'https://shopee.sg/...'
```

## Limits and expectations

- Offers are **affiliate-program listings**, not a scrape of every SKU on a storefront.
- Shopee enforces **rate limits**; cache on the client where possible.
- Usage must follow Shopee Affiliate **terms of service**.

Implementation: `api/pkg/shopeeaffiliate/`, handlers in `api/handler/shopee_affiliate.go`.