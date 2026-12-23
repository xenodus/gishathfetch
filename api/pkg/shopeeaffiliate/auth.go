package shopeeaffiliate

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
)

// BuildAuthorization returns the Shopee Affiliate Open API Authorization header value.
// Signature = SHA256(appID + timestamp + payload + secret) as lowercase hex.
func BuildAuthorization(appID, secret, payload string, timestamp int64) string {
	base := fmt.Sprintf("%s%d%s%s", appID, timestamp, payload, secret)
	sum := sha256.Sum256([]byte(base))
	return fmt.Sprintf("SHA256 Credential=%s, Timestamp=%d, Signature=%s", appID, timestamp, hex.EncodeToString(sum[:]))
}