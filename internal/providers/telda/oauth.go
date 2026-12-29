package telda

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

var (
	// ErrInvalidClientID enforces that Telda CIMD client_id values are HTTPS URLs.
	ErrInvalidClientID = errors.New("telda CIMD client_id must be an https URL")
	// ErrIssuerMismatch rejects callbacks whose iss parameter does not match auth.telda.app.
	ErrIssuerMismatch = errors.New("oauth callback issuer mismatch")
	// ErrUnexpectedWriteScope rejects token responses that grant write privileges.
	ErrUnexpectedWriteScope = errors.New("refusing token containing trading:write scope in read-only mode")
)

// PKCEPair holds a generated S256 verifier (kept server-side) and public challenge.
type PKCEPair struct {
	Verifier  string
	Challenge string
}

// ClientMetadataDocument matches the OAuth Client ID Metadata Document format
// advertised by auth.telda.app (client_id_metadata_document_supported: true).
type ClientMetadataDocument struct {
	ClientID                string   `json:"client_id"`
	ClientName              string   `json:"client_name"`
	RedirectURIs            []string `json:"redirect_uris"`
	GrantTypes              []string `json:"grant_types"`
	ResponseTypes           []string `json:"response_types"`
	TokenEndpointAuthMethod string   `json:"token_endpoint_auth_method"`
	Scope                   string   `json:"scope"`
}

// NewClientMetadataDocument builds a read-only CIMD document ready to host at clientIDURL.
func NewClientMetadataDocument(clientIDURL, redirectURI string) (ClientMetadataDocument, error) {
	if err := validateHTTPSURL(clientIDURL); err != nil {
		return ClientMetadataDocument{}, err
	}
	return ClientMetadataDocument{
		ClientID:                strings.TrimSpace(clientIDURL),
		ClientName:              "EGX Market Dashboard (Local Read-Only)",
		RedirectURIs:            []string{strings.TrimSpace(redirectURI)},
		GrantTypes:              []string{"authorization_code", "refresh_token"},
		ResponseTypes:           []string{"code"},
		TokenEndpointAuthMethod: "none",
		Scope:                   ReadOnlyScope,
	}, nil
}

// NewPKCEPair generates a random RFC 7636 verifier and its S256 challenge.
func NewPKCEPair() (PKCEPair, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return PKCEPair{}, err
	}
	verifier := base64.RawURLEncoding.EncodeToString(buf)
	sum := sha256.Sum256([]byte(verifier))
	challenge := base64.RawURLEncoding.EncodeToString(sum[:])
	return PKCEPair{Verifier: verifier, Challenge: challenge}, nil
}

// NewStateToken generates a random URL-safe CSRF state token.
func NewStateToken() (string, error) {
	buf := make([]byte, 24)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

// BuildAuthorizeURL constructs the OAuth 2.1 authorization URL requesting
// strictly ReadOnlyScope ("trading:read") and PKCE S256 — never trading:write.
func BuildAuthorizeURL(clientIDURL, redirectURI, state, challenge string) (string, error) {
	if err := validateHTTPSURL(clientIDURL); err != nil {
		return "", err
	}
	q := url.Values{}
	q.Set("response_type", "code")
	q.Set("client_id", strings.TrimSpace(clientIDURL))
	q.Set("redirect_uri", strings.TrimSpace(redirectURI))
	q.Set("scope", ReadOnlyScope)
	q.Set("state", state)
	q.Set("code_challenge", challenge)
	q.Set("code_challenge_method", "S256")
	q.Set("resource", DefaultMCPURL)
	return DefaultAuthorizeURL + "?" + q.Encode(), nil
}

// ValidateCallbackIssuer verifies authorization_response_iss_parameter_supported.
func ValidateCallbackIssuer(iss string) error {
	if strings.TrimRight(strings.TrimSpace(iss), "/") != DefaultIssuer {
		return ErrIssuerMismatch
	}
	return nil
}

// OAuthClient performs token exchange, refresh, and revocation against auth.telda.app.
type OAuthClient struct {
	httpClient *http.Client
	tokenURL   string
	revokeURL  string
}

// NewOAuthClient returns an OAuth client targeting Telda's verified endpoints.
func NewOAuthClient(tokenURL, revokeURL string) *OAuthClient {
	if strings.TrimSpace(tokenURL) == "" {
		tokenURL = DefaultTokenURL
	}
	if strings.TrimSpace(revokeURL) == "" {
		revokeURL = DefaultRevokeURL
	}
	return &OAuthClient{
		httpClient: &http.Client{Timeout: 15 * time.Second},
		tokenURL:   tokenURL,
		revokeURL:  revokeURL,
	}
}

type tokenResponseBody struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	TokenType    string `json:"token_type"`
	Scope        string `json:"scope"`
	ExpiresIn    int64  `json:"expires_in"`
	Error        string `json:"error"`
}

// ExchangeCode swaps an authorization code and PKCE verifier for a read-only TokenSet.
func (c *OAuthClient) ExchangeCode(ctx context.Context, clientIDURL, redirectURI, code, verifier string) (TokenSet, error) {
	if err := validateHTTPSURL(clientIDURL); err != nil {
		return TokenSet{}, err
	}
	form := url.Values{}
	form.Set("grant_type", "authorization_code")
	form.Set("client_id", strings.TrimSpace(clientIDURL))
	form.Set("redirect_uri", strings.TrimSpace(redirectURI))
	form.Set("code", strings.TrimSpace(code))
	form.Set("code_verifier", verifier)
	form.Set("resource", DefaultMCPURL)
	return c.postToken(ctx, form)
}

// Refresh refreshes an expired access token using a refresh token.
func (c *OAuthClient) Refresh(ctx context.Context, clientIDURL, refreshToken string) (TokenSet, error) {
	if err := validateHTTPSURL(clientIDURL); err != nil {
		return TokenSet{}, err
	}
	form := url.Values{}
	form.Set("grant_type", "refresh_token")
	form.Set("client_id", strings.TrimSpace(clientIDURL))
	form.Set("refresh_token", refreshToken)
	form.Set("scope", ReadOnlyScope)
	form.Set("resource", DefaultMCPURL)
	return c.postToken(ctx, form)
}

// Revoke revokes a token at auth.telda.app/revoke.
func (c *OAuthClient) Revoke(ctx context.Context, clientIDURL, token string) error {
	if strings.TrimSpace(token) == "" {
		return nil
	}
	if err := validateHTTPSURL(clientIDURL); err != nil {
		return err
	}
	form := url.Values{}
	form.Set("client_id", strings.TrimSpace(clientIDURL))
	form.Set("token", token)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.revokeURL, strings.NewReader(form.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(res.Body, 4096))
	if res.StatusCode >= 400 {
		return fmt.Errorf("token revocation failed with HTTP %d", res.StatusCode)
	}
	return nil
}

func (c *OAuthClient) postToken(ctx context.Context, form url.Values) (TokenSet, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.tokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return TokenSet{}, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")

	res, err := c.httpClient.Do(req)
	if err != nil {
		return TokenSet{}, err
	}
	defer res.Body.Close()

	body, err := io.ReadAll(io.LimitReader(res.Body, 64*1024))
	if err != nil {
		return TokenSet{}, err
	}

	var tr tokenResponseBody
	if err := json.Unmarshal(body, &tr); err != nil {
		return TokenSet{}, fmt.Errorf("invalid oauth token response (HTTP %d)", res.StatusCode)
	}
	if res.StatusCode != http.StatusOK {
		code := tr.Error
		if code == "" {
			code = "token_error"
		}
		return TokenSet{}, fmt.Errorf("oauth token endpoint rejected request (%s, HTTP %d)", code, res.StatusCode)
	}
	if strings.TrimSpace(tr.AccessToken) == "" {
		return TokenSet{}, errors.New("oauth token response missing access_token")
	}
	for _, sc := range strings.Fields(tr.Scope) {
		if sc == "trading:write" {
			return TokenSet{}, ErrUnexpectedWriteScope
		}
	}
	var expiresAt time.Time
	if tr.ExpiresIn > 0 {
		expiresAt = time.Now().UTC().Add(time.Duration(tr.ExpiresIn) * time.Second)
	}
	return TokenSet{
		AccessToken:  tr.AccessToken,
		RefreshToken: tr.RefreshToken,
		TokenType:    tr.TokenType,
		Scope:        tr.Scope,
		ExpiresAt:    expiresAt,
	}, nil
}

func validateHTTPSURL(raw string) error {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Scheme != "https" || u.Host == "" {
		return ErrInvalidClientID
	}
	return nil
}
