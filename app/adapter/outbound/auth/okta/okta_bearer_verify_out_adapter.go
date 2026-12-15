package okta

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"strings"
	"time"

	"github.com/auth0/go-jwt-middleware/v2/jwks"
	"github.com/auth0/go-jwt-middleware/v2/validator"
)

type CustomClaims struct {
	Username  string
	claimName string
}

func (c *CustomClaims) UnmarshalJSON(data []byte) error {
	var claims map[string]json.RawMessage
	if err := json.Unmarshal(data, &claims); err != nil {
		return err
	}
	value, ok := claims[c.claimName]
	if !ok {
		return errors.New("missing username claim")
	}
	if err := json.Unmarshal(value, &c.Username); err != nil {
		return err
	}
	if c.Username == "" {
		return errors.New("missing username")
	}
	return nil
}

func (c *CustomClaims) Validate(context.Context) error {
	if strings.TrimSpace(c.Username) == "" {
		return errors.New("username claim is empty")
	}
	return nil
}

func NewOktaValidatorService(domain, audience, usernameClaim string) (*validator.Validator, error) {
	if !strings.HasPrefix(domain, "http://") && !strings.HasPrefix(domain, "https://") {
		domain = "https://" + domain
	}
	if !strings.HasSuffix(domain, "/") {
		domain = domain + "/"
	}

	issuerURL, err := url.Parse(domain)
	if err != nil {
		return nil, err
	}

	provider := jwks.NewCachingProvider(issuerURL, 5*time.Minute)

	var audiences []string
	if audience != "" {
		audiences = []string{audience}
	}

	return validator.New(
		provider.KeyFunc,
		validator.RS256,
		issuerURL.String(),
		audiences,
		validator.WithAllowedClockSkew(time.Minute),
		validator.WithCustomClaims(func() validator.CustomClaims {
			return &CustomClaims{claimName: usernameClaim}
		}),
	)
}
