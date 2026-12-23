package shopeeaffiliate

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestBuildAuthorization_MatchesSHA256Concat(t *testing.T) {
	appID := "test-app-id"
	secret := "test-secret"
	payload := `{"query":"{ productOfferV2(limit: 1) { nodes { itemId } } }"}`
	timestamp := int64(1700000000)

	auth := BuildAuthorization(appID, secret, payload, timestamp)

	base := fmt.Sprintf("%s%d%s%s", appID, timestamp, payload, secret)
	sum := sha256.Sum256([]byte(base))
	expectedSig := hex.EncodeToString(sum[:])

	require.Equal(t,
		fmt.Sprintf("SHA256 Credential=%s, Timestamp=%d, Signature=%s", appID, timestamp, expectedSig),
		auth,
	)
}