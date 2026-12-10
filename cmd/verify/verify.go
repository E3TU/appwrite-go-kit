package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/E3TU/appwrite-go-kit"
	"github.com/appwrite/sdk-for-go/v7/query"
	"github.com/appwrite/sdk-for-go/v7/users"
)

// verify runs connectivity and ID existence checks against the deployment.
//
// Checks, in order: the server version, that the project answers,
// authentication with the API key, then the configured database and bucket
// ids. Every check reports one line; any failure makes the command exit
// non-zero.
func verify() error {
	cfg, err := loadEnv()
	if err != nil {
		return err
	}

	b, err := base.New(cfg)
	if err != nil {
		return err
	}

	v := &verifier{
		client:   &http.Client{Timeout: base.DefaultTimeout},
		endpoint: strings.TrimRight(cfg.Endpoint, "/"),
		project:  cfg.ProjectID,
		apiKey:   cfg.APIKey,
	}

	var failed int
	check := func(name string, err error) {
		if err != nil {
			failed++
			fmt.Printf("FAIL  %-12s %v\n", name, err)
			return
		}
		fmt.Printf("ok    %s\n", name)
	}

	// /health/status was removed in newer releases; /health/version is the
	// one route every supported version still serves.
	var health struct {
		Version string `json:"version"`
	}
	check("version", v.getJSON("/health/version", &health))
	if health.Version != "" {
		fmt.Printf("     %-12s %s\n", "", health.Version)
		if health.Version < base.AppwriteMinVersion || health.Version > base.AppwriteMaxVersion {
			fmt.Printf("WARN  %-12s server %s is outside the tested range %s-%s\n",
				"", health.Version, base.AppwriteMinVersion, base.AppwriteMaxVersion)
		}
	}

	// /account without a session answers 401 for a real project and its own
	// error body for an unknown one, so a 401 proves the project id resolves.
	check("project", v.expectStatus("/account", http.StatusUnauthorized))

	// A keyed admin route proves the API key itself, not just the project.
	check("api key", v.expectStatus("/users?limit=1", http.StatusOK))

	// Prove the SDK wiring end to end: this is the client the app will use.
	check("sdk client", sdkProbe(b))

	if cfg.DB != nil && cfg.DB.DatabaseID != "" {
		check("database", v.getJSON("/tablesdb/"+url.PathEscape(cfg.DB.DatabaseID), nil))
	}
	if s := cfg.Storage; s != nil && s.DefaultBucketID != "" {
		check("bucket", v.getJSON("/storage/buckets/"+url.PathEscape(s.DefaultBucketID), nil))
	}

	if failed > 0 {
		return fmt.Errorf("%d check(s) failed", failed)
	}

	fmt.Println("all checks passed")
	return nil
}

// sdkProbe calls Appwrite through the library's own SDK client.
//
// It lists one user, which needs a valid key. A nil error means the endpoint,
// project and key all reached the server through the real client the app uses,
// so this catches header or configuration mistakes the raw HTTP checks miss.
func sdkProbe(b *base.Base) error {
	svc := users.New(b.Client())
	// Build the query with the SDK helper: Appwrite expects a JSON encoded
	// query and rejects a hand-written "limit(1)".
	_, err := svc.List(svc.WithListQueries([]string{query.Limit(1)}))
	return err
}

type verifier struct {
	client   *http.Client
	endpoint string
	project  string
	apiKey   string
}

// getJSON performs a GET and optionally decodes a 2xx body.
func (v *verifier) getJSON(path string, out any) error {
	resp, body, err := v.do(path)
	if err != nil {
		return err
	}
	if resp.StatusCode >= 300 {
		return fmt.Errorf("HTTP %d: %s", resp.StatusCode, shorten(body))
	}
	if out != nil && len(body) > 0 {
		if err := json.Unmarshal(body, out); err != nil {
			return fmt.Errorf("decode response: %w", err)
		}
	}
	return nil
}

// expectStatus performs a GET and requires one exact status code.
func (v *verifier) expectStatus(path string, want int) error {
	resp, body, err := v.do(path)
	if err != nil {
		return err
	}
	if resp.StatusCode != want {
		return fmt.Errorf("HTTP %d, want %d: %s", resp.StatusCode, want, shorten(body))
	}
	return nil
}

func (v *verifier) do(path string) (*http.Response, []byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), base.DefaultTimeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, v.endpoint+path, nil)
	if err != nil {
		return nil, nil, err
	}
	req.Header.Set("X-Appwrite-Project", v.project)
	req.Header.Set("X-Appwrite-Response-Format", base.ResponseFormat)
	if v.apiKey != "" {
		req.Header.Set("X-Appwrite-Key", v.apiKey)
	}

	resp, err := v.client.Do(req)
	if err != nil {
		return nil, nil, err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	return resp, body, nil
}

func shorten(b []byte) string {
	s := strings.TrimSpace(string(b))
	if len(s) > 200 {
		return s[:200] + "..."
	}
	return s
}
