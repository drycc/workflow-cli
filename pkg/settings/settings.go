package settings

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	drycc "github.com/drycc/controller-sdk-go"
	"github.com/drycc/workflow-cli/pkg/i18n"
	"github.com/drycc/workflow-cli/version"
)

// DefaultResponseLimit is the default number of responses to return on requests that can
// be limited.
const DefaultResponseLimit = 100

// UserAgent is the user agent used by the CLI
var UserAgent = "Drycc Client " + version.Version

type settingsFile struct {
	Username   string `json:"username"`
	VerifySSL  bool   `json:"ssl_verify"`
	Controller string `json:"controller"`
	Token      string `json:"token"`
	Limit      int    `json:"response_limit"`
	Workspace  string `json:"workspace"`
	CACert     string `json:"ca_cert,omitempty"`
}

// Settings is the settings object created from the settings file.
type Settings struct {
	Username  string
	Limit     int
	Client    *drycc.Client
	Workspace string
	CACert    string
	readOnly  bool
}

// Load loads a new client from environment variables or a settings file.
func Load(cf string) (*Settings, error) {
	token, tokenSet := os.LookupEnv("DRYCC_TOKEN")
	endpoint, endpointSet := os.LookupEnv("DRYCC_ENDPOINT")
	if tokenSet || endpointSet {
		return loadEnvironment(token, endpoint)
	}

	filename := locateSettingsFile(cf)

	if _, err := os.Stat(filename); err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf(i18n.T(`client configuration file not found at: %s
Are you logged in? Use 'drycc login' or 'drycc register' to get started`), filename)
		}

		return nil, err
	}

	contents, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}

	sF := settingsFile{}
	if err = json.Unmarshal(contents, &sF); err != nil {
		return nil, err
	}

	c, err := drycc.New(sF.VerifySSL, normalizeControllerURLWithWarning(sF.Controller), sF.Token)
	if err != nil {
		return nil, err
	}
	if sF.CACert != "" {
		if err := c.SetCACertFile(sF.CACert); err != nil {
			return nil, err
		}
	}

	// Set a custom user agent
	c.UserAgent = UserAgent

	settings := Settings{}
	settings.Username = sF.Username
	settings.Client = c
	settings.Workspace = sF.Workspace
	settings.CACert = sF.CACert

	// If users have defined a custom response limit, respect it.
	if sF.Limit > 0 {
		settings.Limit = sF.Limit
	} else {
		settings.Limit = DefaultResponseLimit
	}

	return &settings, nil
}

func loadEnvironment(token, endpoint string) (*Settings, error) {
	if token == "" || endpoint == "" {
		return nil, errors.New(i18n.T("DRYCC_TOKEN and DRYCC_ENDPOINT must both be set and non-empty"))
	}

	verifySSL := true
	if value, ok := os.LookupEnv("DRYCC_SSL_VERIFY"); ok {
		parsed, err := strconv.ParseBool(value)
		if err != nil {
			return nil, fmt.Errorf(i18n.T("invalid DRYCC_SSL_VERIFY value %q: %w"), value, err)
		}
		verifySSL = parsed
	}

	limit := DefaultResponseLimit
	if value, ok := os.LookupEnv("DRYCC_RESPONSE_LIMIT"); ok {
		parsed, err := strconv.Atoi(value)
		if err != nil {
			return nil, fmt.Errorf(i18n.T("invalid DRYCC_RESPONSE_LIMIT value %q: %w"), value, err)
		}
		limit = parsed
	}

	client, err := drycc.New(verifySSL, normalizeControllerURLWithWarning(endpoint), token)
	if err != nil {
		return nil, err
	}
	caCert := os.Getenv("DRYCC_CA_CERT")
	if caCert != "" {
		if err := client.SetCACertFile(caCert); err != nil {
			return nil, fmt.Errorf(i18n.T("DRYCC_CA_CERT: %w"), err)
		}
	}
	client.UserAgent = UserAgent

	return &Settings{
		Username:  os.Getenv("DRYCC_USER"),
		Limit:     limit,
		Client:    client,
		Workspace: os.Getenv("DRYCC_WORKSPACE"),
		CACert:    caCert,
		readOnly:  true,
	}, nil
}

// Save settings to a file
func (s *Settings) Save(cf string) (string, error) {
	if s.readOnly {
		return "", errors.New(i18n.T("environment settings are read-only; set DRYCC_WORKSPACE to change the workspace"))
	}

	controller, _ := NormalizeControllerURL(s.Client.ControllerURL.String())
	settings := settingsFile{
		Username: s.Username, VerifySSL: s.Client.VerifySSL,
		Controller: controller, Token: s.Client.Token, Limit: s.Limit,
		Workspace: s.Workspace, CACert: s.CACert,
	}

	settingsContents, err := json.Marshal(settings)
	if err != nil {
		return "", err
	}

	filename := locateSettingsFile(cf)

	if err := os.MkdirAll(filepath.Dir(filename), 0o700); err != nil {
		return "", err
	}

	return filename, os.WriteFile(filename, settingsContents, 0o600)
}

// DryccHome returns the path to the user's settings path.
func DryccHome() string {
	dryccHome := filepath.Join(FindHome(), "/.drycc/")
	_, err := os.Stat(dryccHome)
	if os.IsNotExist(err) {
		if err := os.MkdirAll(dryccHome, 0o700); err != nil {
			panic(err)
		}
		return dryccHome
	}
	return dryccHome
}

// Delete user's settings file.
func Delete(cf string) error {
	filename := locateSettingsFile(cf)

	if _, err := os.Stat(filename); err != nil {
		if os.IsNotExist(err) {
			return nil
		}

		return err
	}

	return os.Remove(filename)
}
