package shopeeaffiliate

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"mtg-price-checker-sg/pkg/config"
)

const defaultRequestTimeout = 30 * time.Second

// Client calls the Shopee Affiliate Open API GraphQL endpoint.
type Client struct {
	appID      string
	secret     string
	endpoint   string
	httpClient *http.Client
	now        func() time.Time
}

// NewFromConfig builds a client from SHOPEE_AFFILIATE_* environment variables.
func NewFromConfig() (*Client, error) {
	if !config.ShopeeAffiliateConfigured() {
		return nil, fmt.Errorf("shopee affiliate: %s and %s must be set", config.ShopeeAffiliateAppIDEnv, config.ShopeeAffiliateSecretEnv)
	}
	return NewClient(config.ShopeeAffiliateAppID(), config.ShopeeAffiliateSecret(), config.ShopeeAffiliateGraphQLEndpoint())
}

// NewClient builds a client for the given credentials and GraphQL endpoint.
func NewClient(appID, secret, endpoint string) (*Client, error) {
	appID = strings.TrimSpace(appID)
	secret = strings.TrimSpace(secret)
	endpoint = strings.TrimSpace(endpoint)
	if appID == "" || secret == "" {
		return nil, fmt.Errorf("shopee affiliate: app id and secret are required")
	}
	if endpoint == "" {
		return nil, fmt.Errorf("shopee affiliate: graphql endpoint is required")
	}

	return &Client{
		appID:    appID,
		secret:   secret,
		endpoint: endpoint,
		httpClient: &http.Client{
			Timeout: defaultRequestTimeout,
		},
		now: time.Now,
	}, nil
}

// PostGraphQL sends a GraphQL request and decodes the top-level data object into dest.
func (c *Client) PostGraphQL(ctx context.Context, query string, dest any) error {
	payloadBytes, err := json.Marshal(graphQLRequest{Query: query})
	if err != nil {
		return err
	}
	payload := string(payloadBytes)

	timestamp := c.now().UTC().Unix()
	auth := BuildAuthorization(c.appID, c.secret, payload, timestamp)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint, bytes.NewReader(payloadBytes))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", auth)
	req.Header.Set("Content-Type", "application/json")

	res, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	body, err := io.ReadAll(io.LimitReader(res.Body, 4<<20))
	if err != nil {
		return err
	}
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("shopee affiliate: http %d: %s", res.StatusCode, truncate(string(body), 512))
	}

	var envelope graphQLResponse
	if err := json.Unmarshal(body, &envelope); err != nil {
		return fmt.Errorf("shopee affiliate: decode response: %w", err)
	}
	if len(envelope.Errors) > 0 {
		return fmt.Errorf("shopee affiliate: %s", envelope.Errors[0].Message)
	}
	if envelope.Data == nil {
		return fmt.Errorf("shopee affiliate: empty data")
	}

	dataBytes, err := json.Marshal(envelope.Data)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(dataBytes, dest); err != nil {
		return fmt.Errorf("shopee affiliate: decode data: %w", err)
	}
	return nil
}

type graphQLRequest struct {
	Query string `json:"query"`
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max] + "…"
}