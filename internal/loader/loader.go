// Package loader provides common utility functions and helper methods for the workflow CLI.
package loader

import (
	"errors"

	"github.com/drycc/workflow-cli/pkg/git"
	"github.com/drycc/workflow-cli/pkg/i18n"
	"github.com/drycc/workflow-cli/pkg/settings"
)

func workspaceRequiredError() error {
	return errors.New(i18n.T("no workspace specified, set a default workspace with 'drycc workspaces switch'"))
}

// LoadAppSettings loads settings file, validates workspace, and looks up the app name
func LoadAppSettings(cf string, appID string) (string, *settings.Settings, error) {
	s, err := settings.Load(cf)
	if err != nil {
		return "", nil, err
	}

	if s.Workspace == "" {
		return "", nil, workspaceRequiredError()
	}

	if appID == "" {
		appID, err = git.DetectAppName(git.DefaultCmd, s.Client.ControllerURL.Host)
		if err != nil {
			return "", nil, err
		}
	}

	return appID, s, nil
}

// LoadWorkspace resolves the workspace name from the default workspace in settings.
// If no default workspace is set, it returns an error prompting the user to use "drycc workspaces switch".
func LoadWorkspace(cf string) (string, *settings.Settings, error) {
	s, err := settings.Load(cf)
	if err != nil {
		return "", nil, err
	}

	if s.Workspace == "" {
		return "", nil, workspaceRequiredError()
	}

	return s.Workspace, s, nil
}
