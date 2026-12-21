package commands

import (
	"bytes"
	"crypto/tls"
	"encoding/pem"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/drycc/workflow-cli/pkg/settings"
	"github.com/drycc/workflow-cli/pkg/testutil"
	"github.com/stretchr/testify/assert"
)

const keyFixture = "fdbf3b34742e4ed2be4dfa848af13007"

func TestLogin(t *testing.T) {
	t.Parallel()

	cf, server, err := testutil.NewTestServerAndClient()
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()

	const tokenFixture = "eaf2d1d85f6b410b81d94bfec159019b"
	location := fmt.Sprintf("%s/v2/login/drycc/?key=%s", server.Server.URL, keyFixture)
	loginBodies := make(chan []byte, 1)
	var openedURL string
	var b bytes.Buffer
	cmdr := DryccCmd{
		WOut:              &b,
		WErr:              &b,
		ConfigFile:        cf,
		tokenPollInterval: time.Millisecond,
		tokenPollTimeout:  time.Second,
		browserOpener: func(URL string) error {
			openedURL = URL
			return nil
		},
	}

	server.Mux.HandleFunc("/v2/", func(w http.ResponseWriter, _ *http.Request) {
		testutil.SetHeaders(w)
		w.WriteHeader(http.StatusUnauthorized)
		fmt.Fprint(w, `{}`)
	})

	server.Mux.HandleFunc("/v2/auth/login/", func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		loginBodies <- body
		testutil.SetHeaders(w)
		w.Header().Set("Location", location)
		w.WriteHeader(http.StatusFound)
	})

	server.Mux.HandleFunc(fmt.Sprintf("/v2/auth/token/%s/", keyFixture), func(w http.ResponseWriter, _ *http.Request) {
		testutil.SetHeaders(w)
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, `{"username":"test-user","token":%q}`, tokenFixture)
	})

	err = cmdr.Login(server.Server.URL, false, "")
	assert.NoError(t, err)
	assert.Empty(t, <-loginBodies)
	assert.Equal(t, location, openedURL)
	assert.Contains(t, b.String(), "Logged in as test-user\n")
	assert.NotContains(t, b.String(), tokenFixture)

	s, err := settings.Load(cf)
	assert.NoError(t, err)
	assert.Equal(t, "test-user", s.Username)
	assert.Equal(t, tokenFixture, s.Client.Token)
	assert.Empty(t, s.CACert)
}

func newLoginTestServer(t *testing.T, key, token string) (*testutil.TestServer, string) {
	t.Helper()

	server := testutil.NewTestServer()
	t.Cleanup(server.Close)

	location := fmt.Sprintf("%s/v2/login/drycc/?key=%s", server.Server.URL, key)
	server.Mux.HandleFunc("/v2/", func(w http.ResponseWriter, _ *http.Request) {
		testutil.SetHeaders(w)
		w.WriteHeader(http.StatusUnauthorized)
		fmt.Fprint(w, `{}`)
	})
	server.Mux.HandleFunc("/v2/auth/login/", func(w http.ResponseWriter, _ *http.Request) {
		testutil.SetHeaders(w)
		w.Header().Set("Location", location)
		w.WriteHeader(http.StatusFound)
	})
	server.Mux.HandleFunc(fmt.Sprintf("/v2/auth/token/%s/", key), func(w http.ResponseWriter, _ *http.Request) {
		testutil.SetHeaders(w)
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, `{"username":"test-user","token":%q}`, token)
	})

	return server, location
}

func newLoginCommand(t *testing.T, output *bytes.Buffer) DryccCmd {
	t.Helper()

	return DryccCmd{
		WOut:              output,
		WErr:              output,
		ConfigFile:        filepath.Join(t.TempDir(), "client.json"),
		tokenPollInterval: time.Millisecond,
		tokenPollTimeout:  time.Second,
		browserOpener: func(string) error {
			return nil
		},
	}
}

func writeTestCertificate(t *testing.T, server *testutil.TestServer) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "ca.pem")
	data := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: server.Server.Certificate().Raw})
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLoginTLSFailureHint(t *testing.T) {
	t.Parallel()

	server, _ := newLoginTestServer(t, keyFixture, "token-value")
	var b bytes.Buffer
	cmdr := newLoginCommand(t, &b)

	err := cmdr.Login(server.Server.URL, true, "")

	if assert.Error(t, err) {
		var certVerifyErr *tls.CertificateVerificationError
		assert.ErrorAs(t, err, &certVerifyErr)
		assert.Contains(t, err.Error(), "--ca-cert")
		assert.Contains(t, err.Error(), "--ssl-verify=false")
	}
}

func TestLoginWithCACert(t *testing.T) {
	t.Parallel()

	server, location := newLoginTestServer(t, keyFixture, "token-value")
	caFile := writeTestCertificate(t, server)
	var b bytes.Buffer
	cmdr := newLoginCommand(t, &b)

	err := cmdr.Login(server.Server.URL, true, caFile)
	assert.NoError(t, err)
	assert.Contains(t, b.String(), location)
	assert.Contains(t, b.String(), "Logged in as test-user\n")

	s, err := settings.Load(cmdr.ConfigFile)
	assert.NoError(t, err)
	assert.Equal(t, "test-user", s.Username)
	assert.Equal(t, "token-value", s.Client.Token)
	assert.True(t, s.Client.VerifySSL)
	assert.Equal(t, caFile, s.CACert)
}

func TestLoginUpgradesHTTPController(t *testing.T) {
	t.Parallel()

	server, _ := newLoginTestServer(t, keyFixture, "token-value")
	httpController := strings.Replace(server.Server.URL, "https://", "http://", 1)
	var b bytes.Buffer
	cmdr := newLoginCommand(t, &b)

	err := cmdr.Login(httpController, false, "")
	assert.NoError(t, err)
	assert.Contains(t, b.String(), "no longer supported")

	s, err := settings.Load(cmdr.ConfigFile)
	assert.NoError(t, err)
	assert.Equal(t, server.Server.URL, s.Client.ControllerURL.String())
}

func TestLogout(t *testing.T) {
	cf, server, err := testutil.NewTestServerAndClient()
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	var b bytes.Buffer
	cmdr := DryccCmd{WOut: &b, ConfigFile: cf}

	err = cmdr.Logout()
	assert.NoError(t, err)
	assert.Equal(t, b.String(), "Logged out\n", "output")
}

func TestWhoami(t *testing.T) {
	t.Parallel()

	cf, server, err := testutil.NewTestServerAndClient()
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	var b bytes.Buffer
	cmdr := DryccCmd{WOut: &b, ConfigFile: cf}

	server.Mux.HandleFunc("/v2/auth/whoami/", func(w http.ResponseWriter, _ *http.Request) {
		testutil.SetHeaders(w)
		fmt.Fprintf(w, `{
  "email": "test@example.com",
  "username": "test",
  "first_name": "",
  "last_name": "",
  "is_superuser": true,
  "is_staff": true,
  "groups": [],
  "user_permissions": [],
  "last_login": "2016-09-12T22:15:26Z",
  "date_joined": "2015-09-12T22:15:26Z",
  "is_active": true
}`)
	})

	err = cmdr.Whoami(false)
	assert.NoError(t, err)
	expected := fmt.Sprintf("You are test at %s, workspace test-workspace\n", server.Server.URL)
	assert.Equal(t, b.String(), expected, "output")
}

func TestWhoamiWithWorkspace(t *testing.T) {
	t.Parallel()

	cf, server, err := testutil.NewTestServerAndClient()
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	var b bytes.Buffer
	cmdr := DryccCmd{WOut: &b, ConfigFile: cf}

	// Set workspace in config
	s, err := settings.Load(cf)
	assert.NoError(t, err)
	s.Workspace = "my-workspace"
	_, err = s.Save(cf)
	assert.NoError(t, err)

	server.Mux.HandleFunc("/v2/auth/whoami/", func(w http.ResponseWriter, _ *http.Request) {
		testutil.SetHeaders(w)
		fmt.Fprintf(w, `{
  "email": "test@example.com",
  "username": "test",
  "first_name": "",
  "last_name": "",
  "is_superuser": true,
  "is_staff": true,
  "groups": [],
  "user_permissions": [],
  "last_login": "2016-09-12T22:15:26Z",
  "date_joined": "2015-09-12T22:15:26Z",
  "is_active": true
}`)
	})

	err = cmdr.Whoami(false)
	assert.NoError(t, err)
	expected := fmt.Sprintf("You are test at %s, workspace my-workspace\n", server.Server.URL)
	assert.Equal(t, b.String(), expected, "output")
}

func TestWhoamiAll(t *testing.T) {
	t.Parallel()

	cf, server, err := testutil.NewTestServerAndClient()
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	var b bytes.Buffer
	cmdr := DryccCmd{WOut: &b, ConfigFile: cf}

	server.Mux.HandleFunc("/v2/auth/whoami/", func(w http.ResponseWriter, _ *http.Request) {
		testutil.SetHeaders(w)
		fmt.Fprintf(w, `{
  "email": "test@example.com",
  "username": "test",
  "first_name": "test",
  "last_name": "test",
  "is_superuser": true,
  "is_staff": true,
  "groups": [],
  "user_permissions": [],
  "last_login": "2016-09-12T22:15:26Z",
  "date_joined": "2015-09-12T22:15:26Z",
  "is_active": true
}`)
	})

	err = cmdr.Whoami(true)
	assert.NoError(t, err)
	expected := `ID: 0
Username: test
Email: test@example.com
First Name: test
Last Name: test
Last Login: 2016-09-12T22:15:26Z
Is Superuser: true
Is Staff: true
Is Active: true
Date Joined: 2015-09-12T22:15:26Z
`
	assert.Equal(t, b.String(), expected, "output")
}
