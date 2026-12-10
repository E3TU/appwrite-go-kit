package auth

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/appwrite/sdk-for-go/v7/account"
	"github.com/appwrite/sdk-for-go/v7/client"
)

// Session is the credential material found on an incoming request.
type Session struct {
	// Secret is the session secret (cookie value or header value).
	Secret string

	// Source records where the secret came from: SourceHeader or SourceCookie.
	Source string
}

const (
	// SourceHeader means the secret came from the configured session header.
	SourceHeader = "header"

	// SourceCookie means the secret came from the session cookie.
	SourceCookie = "cookie"
)

// ExtractSession reads the session secret from r.
//
// Lookup order is fixed for the whole module: the configured session header
// first (when header is non-empty), then the session cookie named cookieName.
// Missing credentials return ErrNoSession.
func ExtractSession(r *http.Request, header, cookieName string) (Session, error) {
	if r == nil {
		return Session{}, ErrNoSession
	}

	if header != "" {
		if v := r.Header.Get(header); v != "" {
			return Session{Secret: v, Source: SourceHeader}, nil
		}
	}

	if cookieName != "" {
		if ck, err := r.Cookie(cookieName); err == nil && ck.Value != "" {
			return Session{Secret: ck.Value, Source: SourceCookie}, nil
		}
	}

	return Session{}, ErrNoSession
}

// sdkVerify resolves a session secret through the SDK account API.
//
// It builds a per-request client so the caller's session, and the admin API
// key, never leak onto the shared client.
type sdkVerify struct {
	s *Service
}

// Verify implements Verifier.
//
// The client is reduced to a plain user client: the API key is dropped, because
// Appwrite ignores a session when the request also carries an admin key, and
// the cookie is forwarded as the session cookie rather than a bespoke header.
func (v sdkVerify) Verify(secret string) (*User, error) {
	if secret == "" {
		return nil, ErrNoSession
	}

	c := anonymousClient(v.s.sdk)
	c.AddHeader("Cookie", v.s.cookieName+"="+secret)

	user, err := account.New(c).Get()
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrSessionInvalid, err)
	}

	return &User{
		ID:    user.Id,
		Email: user.Email,
		Name:  user.Name,
	}, nil
}

// anonymousClient is a copy of c without the admin API key.
//
// The header map is copied, not mutated: the SDK client is a value but the map
// is shared with the admin client.
func anonymousClient(c client.Client) client.Client {
	headers := make(map[string]string, len(c.Headers))
	for k, val := range c.Headers {
		if strings.EqualFold(k, "X-Appwrite-Key") {
			continue
		}
		headers[k] = val
	}
	c.Headers = headers
	return c
}
