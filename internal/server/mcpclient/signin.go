package mcpclient

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/modelcontextprotocol/go-sdk/auth"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/modelcontextprotocol/go-sdk/oauthex"
	"golang.org/x/oauth2"

	"github.com/bitbyone/uniflow/internal/server/core/mcps"
)

const (
	// signInTimeout is how long the person has in the browser.
	signInTimeout = 10 * time.Minute
	// renewBefore is how long before it runs out a sign-in is renewed.
	renewBefore = 2 * time.Minute
)

// kept is the secret of a sign-in: the client uniflow registered as, and
// the tokens it got.
type kept struct {
	ClientID     string           `json:"client_id"`
	ClientSecret string           `json:"client_secret,omitempty"`
	TokenURL     string           `json:"token_url"`
	AuthStyle    oauth2.AuthStyle `json:"auth_style"`
	Scopes       []string         `json:"scopes,omitempty"`
	Token        *oauth2.Token    `json:"token"`
}

func parseKept(secret string) (kept, error) {
	var k kept
	if secret == "" {
		return k, mcps.ErrSignIn
	}
	if err := json.Unmarshal([]byte(secret), &k); err != nil || k.Token == nil {
		return k, errors.New("the sign-in kept is not readable: sign in again")
	}
	return k, nil
}

// SignIn asks the server for its sign-in page, registering uniflow with
// it, and waits in the background for what the browser comes back with.
func (c Client) SignIn(ctx context.Context, server, redirect string) (mcps.SignIn, error) {
	bg, cancel := context.WithTimeout(context.WithoutCancel(ctx), signInTimeout)
	page := make(chan string, 1)
	answer := make(chan *auth.AuthorizationResult, 1)
	done := make(chan error, 1)
	var got *kept // written before done
	h, err := auth.NewAuthorizationCodeHandler(&auth.AuthorizationCodeHandlerConfig{
		DynamicClientRegistrationConfig: &auth.DynamicClientRegistrationConfig{Metadata: &oauthex.ClientRegistrationMetadata{
			ClientName: "uniflow", RedirectURIs: []string{redirect},
			GrantTypes: []string{"authorization_code", "refresh_token"}, ResponseTypes: []string{"code"},
		}},
		RedirectURL: redirect, RequestRefreshToken: true, AcceptUnadvertisedIss: true,
		Client: &http.Client{Timeout: 30 * time.Second},
		AuthorizationCodeFetcher: func(ctx context.Context, args *auth.AuthorizationArgs) (*auth.AuthorizationResult, error) {
			select {
			case page <- args.URL:
			default:
				return nil, errors.New("the server asks to sign in a second time")
			}
			select {
			case a := <-answer:
				return a, nil
			case <-ctx.Done():
				return nil, ctx.Err()
			}
		},
		NewTokenSource: func(_ context.Context, cfg *oauth2.Config, t *oauth2.Token) (oauth2.TokenSource, error) {
			got = &kept{ClientID: cfg.ClientID, ClientSecret: cfg.ClientSecret, TokenURL: cfg.Endpoint.TokenURL,
				AuthStyle: cfg.Endpoint.AuthStyle, Scopes: cfg.Scopes, Token: t}
			return oauth2.StaticTokenSource(t), nil
		},
	})
	if err != nil {
		cancel()
		return mcps.SignIn{}, err
	}
	go func() {
		cs, err := c.mcp().Connect(bg, &mcp.StreamableClientTransport{Endpoint: server, OAuthHandler: h, DisableStandaloneSSE: true}, nil)
		if err == nil {
			_ = cs.Close()
		}
		done <- err
	}()
	select {
	case <-ctx.Done():
		cancel()
		return mcps.SignIn{}, ctx.Err()
	case err := <-done:
		cancel()
		if err == nil {
			err = errors.New("the server asks for no sign-in")
		}
		return mcps.SignIn{}, err
	case p := <-page:
		u, err := url.Parse(p)
		if err != nil || u.Scheme != "https" && u.Scheme != "http" {
			cancel()
			return mcps.SignIn{}, errors.New("the server's sign-in page is not a web address")
		}
		state := u.Query().Get("state")
		return mcps.SignIn{URL: p, State: state, Cancel: cancel, Finish: func(ctx context.Context, code, iss string) (string, error) {
			answer <- &auth.AuthorizationResult{Code: code, State: state, Iss: iss}
			select {
			case <-ctx.Done():
				return "", ctx.Err()
			case err := <-done:
				if got == nil {
					if err == nil {
						err = errors.New("the server gave no token")
					}
					return "", err
				}
				b, err := json.Marshal(got)
				return string(b), err
			}
		}}, nil
	}
}

// Renew renews a sign-in that is about to run out. One the server no
// longer renews is mcps.ErrSignIn.
func (c Client) Renew(ctx context.Context, secret string) (string, error) {
	k, err := parseKept(secret)
	if err != nil {
		return "", err
	}
	if k.Token.Expiry.IsZero() || time.Until(k.Token.Expiry) > renewBefore {
		return secret, nil
	}
	if k.Token.RefreshToken == "" {
		if time.Now().Before(k.Token.Expiry) {
			return secret, nil
		}
		return "", mcps.ErrSignIn
	}
	cfg := oauth2.Config{ClientID: k.ClientID, ClientSecret: k.ClientSecret, Scopes: k.Scopes, Endpoint: oauth2.Endpoint{TokenURL: k.TokenURL, AuthStyle: k.AuthStyle}}
	ctx = context.WithValue(ctx, oauth2.HTTPClient, &http.Client{Timeout: 30 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }})
	t, err := cfg.TokenSource(ctx, &oauth2.Token{RefreshToken: k.Token.RefreshToken}).Token()
	var refused *oauth2.RetrieveError
	if errors.As(err, &refused) && refused.Response != nil {
		// Its body may hold what was sent: not in an error.
		if s := refused.Response.StatusCode; s == http.StatusBadRequest || s == http.StatusUnauthorized {
			return "", mcps.ErrSignIn
		}
		return "", fmt.Errorf("renew the sign-in: the server says %s", refused.Response.Status)
	}
	if err != nil {
		return "", fmt.Errorf("renew the sign-in: %w", err)
	}
	k.Token = t
	b, err := json.Marshal(k)
	return string(b), err
}
