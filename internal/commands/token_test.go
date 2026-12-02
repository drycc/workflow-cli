package commands

import (
	"bytes"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	drycc "github.com/drycc/controller-sdk-go"
	"github.com/drycc/controller-sdk-go/api"
	"github.com/drycc/workflow-cli/pkg/testutil"
	"github.com/stretchr/testify/assert"
)

func TestTokensList(t *testing.T) {
	t.Parallel()
	cf, server, err := testutil.NewTestServerAndClient()
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	var b bytes.Buffer
	cmdr := DryccCmd{WOut: &b, ConfigFile: cf}

	server.Mux.HandleFunc("/v2/tokens/", func(w http.ResponseWriter, _ *http.Request) {
		testutil.SetHeaders(w)
		fmt.Fprintf(w, `{
			"count": 2,
			"next": null,
			"previous": null,
			"results": [
				{
					"uuid": "f71e3b18-e702-409e-bd7f-8fb0a66d7b12",
					"owner": "test",
					"alias": "",
					"fuzzy_key": "c8e74fa4cbf...e4954d602ec5ed19ba",
					"created": "2023-04-18T00:00:00UTC",
					"updated": "2023-04-19T00:00:00UTC"
				},
				{
					"uuid": "f71e3b18-e702-499e-bd7f-8fb0a66d7b12",
					"owner": "test",
					"alias": "test",
					"fuzzy_key": "c8e74fa4cbf...e4954d60cec5ed19ba",
					"created": "2023-04-18T10:00:00UTC",
					"updated": "2023-04-19T12:00:00UTC"
				}
			]
		}`)
	})

	err = cmdr.TokensList(-1)
	assert.NoError(t, err)

	assert.Equal(t, b.String(), `UUID                                    OWNER    ALIAS     KEY                                 CREATE                    UPDATED                
f71e3b18-e702-409e-bd7f-8fb0a66d7b12    test     <none>    c8e74fa4cbf...e4954d602ec5ed19ba    2023-04-18T00:00:00UTC    2023-04-19T00:00:00UTC    
f71e3b18-e702-499e-bd7f-8fb0a66d7b12    test     test      c8e74fa4cbf...e4954d60cec5ed19ba    2023-04-18T10:00:00UTC    2023-04-19T12:00:00UTC    
`, "output")
}

func TestTokenDelete(t *testing.T) {
	t.Parallel()
	cf, server, err := testutil.NewTestServerAndClient()
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	var b bytes.Buffer
	cmdr := DryccCmd{WOut: &b, ConfigFile: cf}

	server.Mux.HandleFunc("/v2/tokens/f71e3b18-e702-499e-bd7f-8fb0a66d7b12/", func(w http.ResponseWriter, _ *http.Request) {
		testutil.SetHeaders(w)
		w.WriteHeader(204)
	})

	err = cmdr.TokensRemove("f71e3b18-e702-499e-bd7f-8fb0a66d7b12", "yes")

	assert.NoError(t, err)
	assert.Equal(t, b.String(), "done\n")
}

func newTokenClient(t *testing.T, handler http.HandlerFunc) *drycc.Client {
	t.Helper()

	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	client, err := drycc.New(false, server.URL, "")
	if err != nil {
		t.Fatal(err)
	}
	return client
}

func TestTokensAddUsesBrowserLoginAndRendersTokenOnce(t *testing.T) {
	t.Parallel()

	const tokenFixture = "eaf2d1d85f6b410b81d94bfec159019b"
	location := fmt.Sprintf("/v2/login/drycc/?key=%s", keyFixture)
	var openedURL string
	client := newTokenClient(t, func(w http.ResponseWriter, r *http.Request) {
		testutil.SetHeaders(w)
		switch r.URL.Path {
		case "/v2/auth/login/":
			w.Header().Set("Location", location)
			w.WriteHeader(http.StatusFound)
		case fmt.Sprintf("/v2/auth/token/%s/", keyFixture):
			if alias := r.URL.Query().Get("alias"); alias != "extra" {
				http.Error(w, "unexpected alias", http.StatusBadRequest)
				return
			}
			fmt.Fprintf(w, `{"username":"test-user","token":%q}`, tokenFixture)
		default:
			http.NotFound(w, r)
		}
	})

	var b bytes.Buffer
	cmdr := DryccCmd{
		WOut:              &b,
		WErr:              &b,
		tokenPollInterval: time.Millisecond,
		tokenPollTimeout:  time.Second,
		browserOpener: func(URL string) error {
			openedURL = URL
			return nil
		},
	}
	token, err := cmdr.TokensAdd(client, "extra", "yes", true)

	assert.NoError(t, err)
	if assert.NotNil(t, token) {
		assert.Equal(t, "test-user", token.Username)
		assert.Equal(t, tokenFixture, token.Token)
	}
	assert.Equal(t, location, openedURL)
	assert.Equal(t, 1, strings.Count(b.String(), "test-user"))
	assert.Equal(t, 1, strings.Count(b.String(), tokenFixture))
}

func TestTokensAddRejectsInvalidBrowserLocation(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		location  string
		wantError string
	}{
		{name: "missing Location", wantError: "Location"},
		{name: "malformed Location", location: "://bad", wantError: "Location"},
		{name: "missing key", location: "/v2/login/drycc/", wantError: "key"},
		{name: "empty key", location: "/v2/login/drycc/?key=", wantError: "key"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var tokenRequests atomic.Int32
			client := newTokenClient(t, func(w http.ResponseWriter, r *http.Request) {
				testutil.SetHeaders(w)
				if r.URL.Path == "/v2/auth/login/" {
					w.Header().Set("Location", tt.location)
					w.WriteHeader(http.StatusFound)
					return
				}
				tokenRequests.Add(1)
				http.NotFound(w, r)
			})

			var b bytes.Buffer
			cmdr := DryccCmd{
				WOut:              &b,
				WErr:              &b,
				tokenPollInterval: time.Millisecond,
				tokenPollTimeout:  5 * time.Millisecond,
				browserOpener:     func(string) error { return nil },
			}
			token, err := cmdr.TokensAdd(client, "extra", "yes", true)

			assert.ErrorContains(t, err, tt.wantError)
			assert.Nil(t, token)
			assert.Zero(t, tokenRequests.Load())
			assert.NotContains(t, b.String(), "USERNAME")
		})
	}
}

func TestTokensAddDoesNotRenderFailedToken(t *testing.T) {
	t.Parallel()

	client := newTokenClient(t, func(w http.ResponseWriter, r *http.Request) {
		testutil.SetHeaders(w)
		switch r.URL.Path {
		case "/v2/auth/login/":
			w.Header().Set("Location", fmt.Sprintf("/v2/login/drycc/?key=%s", keyFixture))
			w.WriteHeader(http.StatusFound)
		case fmt.Sprintf("/v2/auth/token/%s/", keyFixture):
			w.WriteHeader(http.StatusUnauthorized)
		default:
			http.NotFound(w, r)
		}
	})

	var b bytes.Buffer
	cmdr := DryccCmd{
		WOut:              &b,
		WErr:              &b,
		tokenPollInterval: time.Millisecond,
		tokenPollTimeout:  5 * time.Millisecond,
		browserOpener:     func(string) error { return nil },
	}
	token, err := cmdr.TokensAdd(client, "extra", "yes", true)

	assert.ErrorIs(t, err, drycc.ErrUnauthorized)
	assert.Nil(t, token)
	assert.NotContains(t, b.String(), "USERNAME")
	assert.NotContains(t, b.String(), "TOKEN")
}

func TestTokensAddCancellationUsesAlias(t *testing.T) {
	t.Parallel()

	var b bytes.Buffer
	cmdr := DryccCmd{WOut: &b}
	token, err := cmdr.TokensAdd(&drycc.Client{}, "my-token", "no", false)

	assert.EqualError(t, err, "cancel the creation of my-token's token, aborting")
	assert.Nil(t, token)
}

func TestDoTokenWaitsForPendingAuthorization(t *testing.T) {
	t.Parallel()

	var calls atomic.Int32
	client := newTokenClient(t, func(w http.ResponseWriter, _ *http.Request) {
		testutil.SetHeaders(w)
		if calls.Add(1) == 1 {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		fmt.Fprint(w, `{"username":"test-user","token":"valid-token"}`)
	})
	cmdr := DryccCmd{tokenPollInterval: time.Millisecond, tokenPollTimeout: time.Second}

	token, err := cmdr.doToken(client, keyFixture, "extra")

	assert.NoError(t, err)
	if assert.NotNil(t, token) {
		assert.Equal(t, "test-user", token.Username)
		assert.Equal(t, "valid-token", token.Token)
	}
	assert.Equal(t, int32(2), calls.Load())
}

func TestDoTokenFailsImmediatelyOnNon404Status(t *testing.T) {
	t.Parallel()

	var calls atomic.Int32
	client := newTokenClient(t, func(w http.ResponseWriter, _ *http.Request) {
		testutil.SetHeaders(w)
		calls.Add(1)
		w.WriteHeader(http.StatusUnauthorized)
	})
	cmdr := DryccCmd{tokenPollInterval: time.Millisecond, tokenPollTimeout: 5 * time.Millisecond}

	token, err := cmdr.doToken(client, keyFixture, "extra")

	assert.ErrorIs(t, err, drycc.ErrUnauthorized)
	assert.Nil(t, token)
	assert.Equal(t, int32(1), calls.Load())
}

func TestDoTokenRejectsMalformedOrInvalidSuccess(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		body string
	}{
		{name: "malformed JSON", body: `{`},
		{name: "missing token", body: `{"username":"test-user"}`},
		{name: "failed token", body: `{"username":"test-user","token":"fail"}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var calls atomic.Int32
			client := newTokenClient(t, func(w http.ResponseWriter, _ *http.Request) {
				testutil.SetHeaders(w)
				calls.Add(1)
				fmt.Fprint(w, tt.body)
			})
			cmdr := DryccCmd{tokenPollInterval: time.Millisecond, tokenPollTimeout: 5 * time.Millisecond}

			token, err := cmdr.doToken(client, keyFixture, "extra")

			assert.Error(t, err)
			assert.Nil(t, token)
			assert.Equal(t, int32(1), calls.Load())
		})
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestDoTokenFailsImmediatelyOnTransportError(t *testing.T) {
	t.Parallel()

	transportErr := errors.New("network unavailable")
	var calls atomic.Int32
	client, err := drycc.New(false, "http://controller.invalid", "")
	if err != nil {
		t.Fatal(err)
	}
	client.HTTPClient.Transport = roundTripFunc(func(*http.Request) (*http.Response, error) {
		calls.Add(1)
		return nil, transportErr
	})
	cmdr := DryccCmd{tokenPollInterval: time.Millisecond, tokenPollTimeout: 5 * time.Millisecond}

	token, err := cmdr.doToken(client, keyFixture, "extra")

	assert.ErrorIs(t, err, transportErr)
	assert.Nil(t, token)
	assert.Equal(t, int32(1), calls.Load())
}

func TestDoTokenReturnsExplicitTimeout(t *testing.T) {
	t.Parallel()

	var calls atomic.Int32
	client := newTokenClient(t, func(w http.ResponseWriter, _ *http.Request) {
		testutil.SetHeaders(w)
		calls.Add(1)
		w.WriteHeader(http.StatusNotFound)
	})
	cmdr := DryccCmd{tokenPollInterval: time.Millisecond, tokenPollTimeout: time.Nanosecond}

	token, err := cmdr.doToken(client, keyFixture, "extra")

	assert.ErrorContains(t, err, "browser login timed out")
	assert.Nil(t, token)
	assert.Equal(t, int32(0), calls.Load(), "an expired deadline must not start a request")
}

func TestDoTokenDoesNotRequestAfterPollingDeadline(t *testing.T) {
	t.Parallel()

	var calls atomic.Int32
	client := newTokenClient(t, func(w http.ResponseWriter, _ *http.Request) {
		testutil.SetHeaders(w)
		if calls.Add(1) == 1 {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		fmt.Fprint(w, `{"username":"test-user","token":"valid-token"}`)
	})
	cmdr := DryccCmd{tokenPollInterval: 100 * time.Millisecond, tokenPollTimeout: 20 * time.Millisecond}

	token, err := cmdr.doToken(client, keyFixture, "extra")

	assert.ErrorContains(t, err, "browser login timed out")
	assert.Nil(t, token)
	assert.Equal(t, int32(1), calls.Load(), "no request may start after the overall deadline")
}

func TestDoTokenBlockedTransportHonorsOverallDeadline(t *testing.T) {
	t.Parallel()

	client, err := drycc.New(false, "http://controller.invalid", "")
	if err != nil {
		t.Fatal(err)
	}
	const originalTimeout = 2 * time.Second
	client.HTTPClient.Timeout = originalTimeout
	release := make(chan struct{})
	var calls atomic.Int32
	client.HTTPClient.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		calls.Add(1)
		select {
		case <-r.Context().Done():
			return nil, r.Context().Err()
		case <-release:
			return nil, errors.New("transport released by test watchdog")
		}
	})
	cmdr := DryccCmd{tokenPollInterval: time.Millisecond, tokenPollTimeout: 20 * time.Millisecond}
	type result struct {
		token *api.AuthTokenResponse
		err   error
	}
	results := make(chan result, 1)
	go func() {
		token, err := cmdr.doToken(client, keyFixture, "extra")
		results <- result{token: token, err: err}
	}()

	select {
	case outcome := <-results:
		assert.ErrorContains(t, outcome.err, "browser login timed out")
		assert.Nil(t, outcome.token)
		assert.Equal(t, int32(1), calls.Load())
		assert.Equal(t, originalTimeout, client.HTTPClient.Timeout, "the caller's HTTP timeout must be restored")
	case <-time.After(500 * time.Millisecond):
		close(release)
		outcome := <-results
		t.Fatalf("blocked transport outlived the overall deadline; released by test watchdog (last error: %v)", outcome.err)
	}
}
