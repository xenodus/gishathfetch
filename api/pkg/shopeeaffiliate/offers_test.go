package shopeeaffiliate

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func Test_buildProductOfferV2Query_IncludesShopAndKeyword(t *testing.T) {
	q := buildProductOfferV2Query(ProductOfferQuery{
		ShopID:  68475578,
		Keyword: "LEGO",
		Page:    2,
		Limit:   10,
		SortType: 2,
	})
	require.Contains(t, q, "shopId: 68475578")
	require.Contains(t, q, `keyword: "LEGO"`)
	require.Contains(t, q, "sortType: 2")
	require.Contains(t, q, "page: 2")
	require.Contains(t, q, "offerLink")
}

func Test_buildGenerateShortLinkMutation_EscapesURL(t *testing.T) {
	m := buildGenerateShortLinkMutation(`https://shopee.sg/foo?a=1&b="x"`, []string{"sub1", "sub2"})
	require.True(t, strings.Contains(m, "generateShortLink"))
	require.Contains(t, m, `subIds: ["sub1", "sub2"]`)
	require.NotContains(t, m, `b="x"`) // URL must be JSON-escaped in GraphQL string
}