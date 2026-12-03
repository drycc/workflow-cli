package commands

import (
	"bytes"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/drycc/workflow-cli/pkg/testutil"
	"github.com/stretchr/testify/assert"
)

func TestWorkspacesSwitch(t *testing.T) {
	t.Parallel()
	cf, server, err := testutil.NewTestServerAndClient()
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	var b bytes.Buffer
	cmdr := DryccCmd{WOut: &b, ConfigFile: cf}

	server.Mux.HandleFunc("/v2/workspaces/my-workspace/", func(w http.ResponseWriter, _ *http.Request) {
		testutil.SetHeaders(w)
		fmt.Fprintf(w, `{
			"name": "my-workspace",
			"email": "test@example.com",
			"created": "2016-08-22T17:40:16Z",
			"updated": "2016-08-22T17:40:16Z"
		}`)
	})

	err = cmdr.WorkspacesSwitch("my-workspace")
	assert.NoError(t, err)
	assert.Contains(t, b.String(), "Switched to workspace my-workspace")
}

func TestWorkspacesSwitchEnvironmentSettings(t *testing.T) {
	server := testutil.NewTestServer()
	defer server.Close()
	t.Setenv("DRYCC_TOKEN", "environment-token")
	t.Setenv("DRYCC_ENDPOINT", server.Server.URL)
	t.Setenv("DRYCC_SSL_VERIFY", "false")
	t.Setenv("DRYCC_USER", "ci-user")
	t.Setenv("DRYCC_WORKSPACE", "environment-workspace")
	t.Setenv("DRYCC_RESPONSE_LIMIT", "25")

	configFile := filepath.Join(t.TempDir(), "client.json")
	var b bytes.Buffer
	cmdr := DryccCmd{WOut: &b, ConfigFile: configFile}
	server.Mux.HandleFunc("/v2/workspaces/my-workspace/", func(w http.ResponseWriter, _ *http.Request) {
		testutil.SetHeaders(w)
		fmt.Fprintf(w, `{
			"name": "my-workspace",
			"email": "test@example.com",
			"created": "2016-08-22T17:40:16Z",
			"updated": "2016-08-22T17:40:16Z"
		}`)
	})

	err := cmdr.WorkspacesSwitch("my-workspace")
	if assert.Error(t, err) {
		assert.Contains(t, err.Error(), "DRYCC_WORKSPACE")
	}
	assert.NotContains(t, b.String(), "Switched to workspace")
	_, statErr := os.Stat(configFile)
	assert.True(t, os.IsNotExist(statErr), "switching with environment settings must not write a profile")
}

func TestWorkspacesSwitchNotFound(t *testing.T) {
	t.Parallel()
	cf, server, err := testutil.NewTestServerAndClient()
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	var b bytes.Buffer
	cmdr := DryccCmd{WOut: &b, ConfigFile: cf}

	server.Mux.HandleFunc("/v2/workspaces/nonexistent/", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	})

	err = cmdr.WorkspacesSwitch("nonexistent")
	assert.Error(t, err)
}
