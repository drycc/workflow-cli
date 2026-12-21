package commands

import (
	"fmt"

	"github.com/drycc/workflow-cli/internal/loader"
	"github.com/drycc/workflow-cli/pkg/git"
	"github.com/drycc/workflow-cli/pkg/i18n"
)

// GitRemote creates a git remote for a drycc app.
func (d *DryccCmd) GitRemote(appID, remote string, force bool) error {
	appID, s, err := loader.LoadAppSettings(d.ConfigFile, appID)
	if err != nil {
		return err
	}

	remoteURL, err := git.RemoteURL(git.DefaultCmd, remote)
	if err != nil {
		// If git remote doesn't exist, create it without issue
		if err == git.ErrRemoteNotFound {
			err := git.CreateRemote(git.DefaultCmd, s.Client.ControllerURL.Host, remote, appID)
			if err != nil {
				return err
			}
			d.Printf(i18n.T("Git remote %s successfully created for app %s.\n"), remote, appID)
			return nil
		}

		return err
	}

	expectedURL := git.RepositoryURL(s.Client.ControllerURL.Host, appID)

	if remoteURL == expectedURL {
		d.Printf(i18n.T("Remote %s already exists and is correctly configured for app %s.\n"), remote, appID)
		return nil
	}

	if force {
		d.Printf(i18n.T("Deleting git remote %s.\n"), remote)
		err := git.DeleteRemote(git.DefaultCmd, remote)
		if err != nil {
			return err
		}
		err = git.CreateRemote(git.DefaultCmd, s.Client.ControllerURL.Host, remote, appID)
		if err != nil {
			return err
		}
		d.Printf(i18n.T("Git remote %s successfully created for app %s.\n"), remote, appID)
		return nil
	}

	return fmt.Errorf(i18n.T("Remote %s already exists, please run 'drycc git remote -f' to overwrite\nExisting remote URL: %s\nWhen forced, will overwrite with: %s"), remote, remoteURL, expectedURL)
}

// GitRemove removes a application git remote from a repository
func (d *DryccCmd) GitRemove(appID string) error {
	appID, s, err := loader.LoadAppSettings(d.ConfigFile, appID)
	if err != nil {
		return err
	}

	err = git.DeleteAppRemotes(git.DefaultCmd, s.Client.ControllerURL.Host, appID)
	if err != nil {
		return err
	}

	d.Printf(i18n.T("Git remotes for app %s removed.\n"), appID)
	return nil
}
