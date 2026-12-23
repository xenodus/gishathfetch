package shopeeaffiliate

// PageInfo is pagination metadata returned by offer list queries.
type PageInfo struct {
	Page        int  `json:"page"`
	Limit       int  `json:"limit"`
	HasNextPage bool `json:"hasNextPage"`
}

// ProductOffer is a commission-eligible product from productOfferV2.
type ProductOffer struct {
	ItemID         int64  `json:"itemId"`
	ShopID         int64  `json:"shopId"`
	ProductName    string `json:"productName"`
	ShopName       string `json:"shopName"`
	ImageURL       string `json:"imageUrl"`
	PriceMin       string `json:"priceMin"`
	PriceMax       string `json:"priceMax"`
	CommissionRate string `json:"commissionRate"`
	Sales          int32  `json:"sales"`
	ProductLink    string `json:"productLink"`
	OfferLink      string `json:"offerLink"`
}

// ProductOfferList is the productOfferV2 connection payload.
type ProductOfferList struct {
	Nodes    []ProductOffer `json:"nodes"`
	PageInfo PageInfo       `json:"pageInfo"`
}

// ShopOffer is a commission-eligible shop from shopOfferV2.
type ShopOffer struct {
	ShopID         int64  `json:"shopId"`
	ShopName       string `json:"shopName"`
	ImageURL       string `json:"imageUrl"`
	CommissionRate string `json:"commissionRate"`
	OriginalLink   string `json:"originalLink"`
	OfferLink      string `json:"offerLink"`
	RatingStar     string `json:"ratingStar"`
}

// ShopOfferList is the shopOfferV2 connection payload.
type ShopOfferList struct {
	Nodes    []ShopOffer `json:"nodes"`
	PageInfo PageInfo    `json:"pageInfo"`
}

// ShortLinkResult is the generateShortLink mutation payload.
type ShortLinkResult struct {
	ShortLink string `json:"shortLink"`
}

type graphQLError struct {
	Message string `json:"message"`
}

type graphQLResponse struct {
	Data   any             `json:"data"`
	Errors []graphQLError  `json:"errors"`
}