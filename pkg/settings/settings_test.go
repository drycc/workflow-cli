package settings

import (
	"encoding/pem"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/drycc/workflow-cli/version"
	"github.com/stretchr/testify/assert"
)

const sFile string = `{"username":"t","ssl_verify":false,"controller":"http://foo.bar","token":"a"}`

func clearEnvironment(t *testing.T) {
	t.Helper()
	for _, key := range []string{
		"DRYCC_TOKEN",
		"DRYCC_ENDPOINT",
		"DRYCC_CA_CERT",
		"DRYCC_SSL_VERIFY",
		"DRYCC_USER",
		"DRYCC_WORKSPACE",
		"DRYCC_RESPONSE_LIMIT",
	} {
		value, exists := os.LookupEnv(key)
		if err := os.Unsetenv(key); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			if exists {
				if err := os.Setenv(key, value); err != nil {
					t.Error(err)
				}
			} else if err := os.Unsetenv(key); err != nil {
				t.Error(err)
			}
		})
	}
}

func createTempProfile(contents string) (string, error) {
	name, err := os.MkdirTemp("", "client")
	if err != nil {
		return "", err
	}

	file := filepath.Join(name, "test.json")

	return file, os.WriteFile(file, []byte(contents), 0o775)
}

type comparison struct {
	key      any
	expected any
}

func TestLoadSave(t *testing.T) {
	clearEnvironment(t)
	// Load profile from file and confirm it is correctly parsed.
	file, err := createTempProfile(sFile)
	if err != nil {
		t.Fatal(err)
	}

	s, err := Load(file)
	if err != nil {
		t.Fatal(err)
	}

	tests := []comparison{
		{
			key:      false,
			expected: s.Client.VerifySSL,
		},
		{
			key:      "a",
			expected: s.Client.Token,
		},
		{
			key:      "t",
			expected: s.Username,
		},
		{
			key:      "https://foo.bar",
			expected: s.Client.ControllerURL.String(),
		},
		{
			key:      100,
			expected: s.Limit,
		},
		{
			key:      "Drycc Client " + version.Version,
			expected: s.Client.UserAgent,
		},
	}

	if err := checkComparisons(tests); err != nil {
		t.Error(err)
	}

	// Modify profile and confirm it is correctly saved
	s.Client.VerifySSL = true
	s.Client.Token = "b"
	s.Username = "c"
	s.Limit = 10

	u, err := url.Parse("http://drycc.test")
	if err != nil {
		t.Fatal(err)
	}

	s.Client.ControllerURL = u

	// Create a tempdir and set as HOME.
	dir, err := os.MkdirTemp("", "drycchome")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	SetHome(dir)

	if _, err = s.Save(file); err != nil {
		t.Fatal(err)
	}

	s, err = Load(file)
	if err != nil {
		t.Fatal(err)
	}

	tests = []comparison{
		{
			key:      true,
			expected: s.Client.VerifySSL,
		},
		{
			key:      "b",
			expected: s.Client.Token,
		},
		{
			key:      "c",
			expected: s.Username,
		},
		{
			key:      "https://drycc.test",
			expected: s.Client.ControllerURL.String(),
		},
		{
			key:      10,
			expected: s.Limit,
		},
		{
			key:      "Drycc Client " + version.Version,
			expected: s.Client.UserAgent,
		},
	}

	if err := checkComparisons(tests); err != nil {
		t.Error(err)
	}
}

func TestLoadEnvironmentWithoutProfile(t *testing.T) {
	clearEnvironment(t)
	t.Setenv("DRYCC_TOKEN", "environment-token")
	t.Setenv("DRYCC_ENDPOINT", "https://environment.example.com")
	t.Setenv("DRYCC_SSL_VERIFY", "false")
	t.Setenv("DRYCC_USER", "ci-user")
	t.Setenv("DRYCC_WORKSPACE", "ci-workspace")
	t.Setenv("DRYCC_RESPONSE_LIMIT", "25")

	file := filepath.Join(t.TempDir(), "client.json")
	s, err := Load(file)
	if err != nil {
		t.Fatal(err)
	}

	assert.Equal(t, "environment-token", s.Client.Token)
	assert.Equal(t, "https://environment.example.com", s.Client.ControllerURL.String())
	assert.False(t, s.Client.VerifySSL)
	assert.Equal(t, UserAgent, s.Client.UserAgent)
	assert.Equal(t, "ci-user", s.Username)
	assert.Equal(t, "ci-workspace", s.Workspace)
	assert.Equal(t, 25, s.Limit)
	_, err = os.Stat(file)
	assert.True(t, os.IsNotExist(err), "loading environment settings must not create a profile")
}

func TestLoadEnvironmentDefaults(t *testing.T) {
	clearEnvironment(t)
	t.Setenv("DRYCC_TOKEN", "environment-token")
	t.Setenv("DRYCC_ENDPOINT", "https://environment.example.com")

	s, err := Load(filepath.Join(t.TempDir(), "client.json"))
	if err != nil {
		t.Fatal(err)
	}

	assert.True(t, s.Client.VerifySSL)
	assert.Empty(t, s.Username)
	assert.Empty(t, s.Workspace)
	assert.Equal(t, DefaultResponseLimit, s.Limit)
}

func TestLoadEnvironmentPrecedenceOverProfile(t *testing.T) {
	clearEnvironment(t)
	file, err := createTempProfile(`{"username":"profile-user","ssl_verify":false,"controller":"http://profile.example.com","token":"profile-token","response_limit":10,"workspace":"profile-workspace"}`)
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(filepath.Dir(file))

	t.Setenv("DRYCC_TOKEN", "environment-token")
	t.Setenv("DRYCC_ENDPOINT", "https://environment.example.com")
	s, err := Load(file)
	if err != nil {
		t.Fatal(err)
	}

	assert.Equal(t, "environment-token", s.Client.Token)
	assert.Equal(t, "https://environment.example.com", s.Client.ControllerURL.String())
	assert.True(t, s.Client.VerifySSL)
	assert.Empty(t, s.Username, "profile username must not be mixed into environment settings")
	assert.Empty(t, s.Workspace, "profile workspace must not be mixed into environment settings")
	assert.Equal(t, DefaultResponseLimit, s.Limit, "profile response limit must not be mixed into environment settings")
}

func TestLoadEnvironmentRequiresBothTriggerVariables(t *testing.T) {
	tests := []struct {
		name        string
		setToken    bool
		token       string
		setEndpoint bool
		endpoint    string
	}{
		{name: "token only", setToken: true, token: "environment-token"},
		{name: "endpoint only", setEndpoint: true, endpoint: "https://environment.example.com"},
		{name: "empty token", setToken: true, setEndpoint: true, endpoint: "https://environment.example.com"},
		{name: "empty endpoint", setToken: true, token: "environment-token", setEndpoint: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			clearEnvironment(t)
			file, err := createTempProfile(sFile)
			if err != nil {
				t.Fatal(err)
			}
			defer os.RemoveAll(filepath.Dir(file))
			if test.setToken {
				t.Setenv("DRYCC_TOKEN", test.token)
			}
			if test.setEndpoint {
				t.Setenv("DRYCC_ENDPOINT", test.endpoint)
			}

			s, err := Load(file)
			assert.Nil(t, s)
			if assert.Error(t, err, "one-sided or empty environment credentials must not fall back to a profile") {
				assert.Contains(t, err.Error(), "DRYCC_TOKEN")
				assert.Contains(t, err.Error(), "DRYCC_ENDPOINT")
			}
		})
	}
}

func TestLoadEnvironmentRejectsMalformedOptionalValues(t *testing.T) {
	tests := []struct {
		name  string
		key   string
		value string
	}{
		{name: "SSL verification", key: "DRYCC_SSL_VERIFY", value: "not-a-bool"},
		{name: "response limit", key: "DRYCC_RESPONSE_LIMIT", value: "not-an-int"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			clearEnvironment(t)
			t.Setenv("DRYCC_TOKEN", "environment-token")
			t.Setenv("DRYCC_ENDPOINT", "https://environment.example.com")
			t.Setenv(test.key, test.value)

			s, err := Load(filepath.Join(t.TempDir(), "client.json"))
			assert.Nil(t, s)
			if assert.Error(t, err) {
				assert.Contains(t, err.Error(), test.key)
			}
		})
	}
}

func TestEnvironmentSaveIsReadOnly(t *testing.T) {
	clearEnvironment(t)
	t.Setenv("DRYCC_TOKEN", "environment-token")
	t.Setenv("DRYCC_ENDPOINT", "https://environment.example.com")

	file := filepath.Join(t.TempDir(), "client.json")
	s, err := Load(file)
	if err != nil {
		t.Fatal(err)
	}
	s.Workspace = "different-workspace"
	filename, err := s.Save(file)
	assert.Empty(t, filename)
	if assert.Error(t, err) {
		assert.Contains(t, err.Error(), "DRYCC_WORKSPACE")
	}
	_, statErr := os.Stat(file)
	assert.True(t, os.IsNotExist(statErr), "read-only settings must not write a token profile")
}

func TestLoadProfileIgnoresOptionalEnvironment(t *testing.T) {
	clearEnvironment(t)
	t.Setenv("DRYCC_SSL_VERIFY", "true")
	t.Setenv("DRYCC_USER", "environment-user")
	t.Setenv("DRYCC_WORKSPACE", "environment-workspace")
	t.Setenv("DRYCC_RESPONSE_LIMIT", "25")

	file, err := createTempProfile(`{"username":"profile-user","ssl_verify":false,"controller":"http://profile.example.com","token":"profile-token","response_limit":10,"workspace":"profile-workspace"}`)
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(filepath.Dir(file))

	s, err := Load(file)
	if err != nil {
		t.Fatal(err)
	}
	assert.Equal(t, "profile-user", s.Username)
	assert.Equal(t, "profile-workspace", s.Workspace)
	assert.Equal(t, 10, s.Limit)
	assert.False(t, s.Client.VerifySSL)
	assert.Equal(t, "profile-token", s.Client.Token)
	assert.Equal(t, "https://profile.example.com", s.Client.ControllerURL.String())
}

func TestLoadUpgradesHTTPController(t *testing.T) {
	clearEnvironment(t)

	file, err := createTempProfile(sFile)
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(filepath.Dir(file))

	s, err := Load(file)
	if err != nil {
		t.Fatal(err)
	}

	assert.Equal(t, "https://foo.bar", s.Client.ControllerURL.String())
}

func TestLoadEnvironmentUpgradesHTTPEndpoint(t *testing.T) {
	clearEnvironment(t)
	t.Setenv("DRYCC_TOKEN", "environment-token")
	t.Setenv("DRYCC_ENDPOINT", "http://environment.example.com")

	s, err := Load(filepath.Join(t.TempDir(), "client.json"))
	if err != nil {
		t.Fatal(err)
	}

	assert.Equal(t, "https://environment.example.com", s.Client.ControllerURL.String())
}

func writeTestCACert(t *testing.T) string {
	t.Helper()

	server := httptest.NewTLSServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	defer server.Close()

	path := filepath.Join(t.TempDir(), "ca.pem")
	data := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: server.Certificate().Raw})
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}

	return path
}

func TestLoadEnvironmentCACert(t *testing.T) {
	clearEnvironment(t)
	ca := writeTestCACert(t)
	t.Setenv("DRYCC_TOKEN", "environment-token")
	t.Setenv("DRYCC_ENDPOINT", "https://environment.example.com")
	t.Setenv("DRYCC_CA_CERT", ca)

	s, err := Load(filepath.Join(t.TempDir(), "client.json"))
	if err != nil {
		t.Fatal(err)
	}

	assert.Equal(t, ca, s.CACert)
}

func TestLoadEnvironmentRejectsMissingCACert(t *testing.T) {
	clearEnvironment(t)
	t.Setenv("DRYCC_TOKEN", "environment-token")
	t.Setenv("DRYCC_ENDPOINT", "https://environment.example.com")
	t.Setenv("DRYCC_CA_CERT", filepath.Join(t.TempDir(), "missing.pem"))

	s, err := Load(filepath.Join(t.TempDir(), "client.json"))
	assert.Nil(t, s)
	assert.Error(t, err)
}

func TestCACertProfileRoundTrip(t *testing.T) {
	clearEnvironment(t)
	ca := writeTestCACert(t)

	file, err := createTempProfile(fmt.Sprintf(`{"username":"t","ssl_verify":true,"controller":"https://foo.bar","token":"a","ca_cert":%q}`, ca))
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(filepath.Dir(file))

	s, err := Load(file)
	if err != nil {
		t.Fatal(err)
	}
	assert.Equal(t, ca, s.CACert)

	if _, err := s.Save(file); err != nil {
		t.Fatal(err)
	}
	contents, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	assert.Contains(t, string(contents), `"ca_cert"`)

	reloaded, err := Load(file)
	if err != nil {
		t.Fatal(err)
	}
	assert.Equal(t, ca, reloaded.CACert)
}

func checkComparisons(tests []comparison) error {
	for _, check := range tests {
		if check.key != check.expected {
			return fmt.Errorf("Expected %v, Got %v", check.key, check.expected)
		}
	}

	return nil
}

func TestDeleteSettings(t *testing.T) {
	t.Parallel()

	file, err := createTempProfile("")
	if err != nil {
		t.Fatal(err)
	}

	if err := Delete(file); err != nil {
		t.Fatal(err)
	}

	if _, err := os.Stat(file); err == nil {
		t.Errorf("File %s exists, supposed to have been deleted.", file)
	}

	// Test the deleting an nonexistent settings file isn't an error.
	if err := Delete(file); err != nil {
		t.Fatal(err)
	}
}

func TestNotLoggedIn(t *testing.T) {
	clearEnvironment(t)

	name, err := os.MkdirTemp("", "client")
	if err != nil {
		t.Fatal(err)
	}

	_, err = Load(filepath.Join(name, "test.json"))
	assert.NotEqual(t, err, nil, "error load")
	if !strings.Contains(err.Error(), "client configuration file not found") {
		t.Error("expected configuration error, Got:", err.Error())
	}
}
