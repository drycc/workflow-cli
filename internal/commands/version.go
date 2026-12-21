package commands

import (
	drycc "github.com/drycc/controller-sdk-go"
	"github.com/drycc/workflow-cli/pkg/i18n"
	"github.com/drycc/workflow-cli/pkg/settings"
	"github.com/drycc/workflow-cli/version"
)

// Version prints the various CLI versions.
func (d *DryccCmd) Version(all bool) error {
	if !all {
		d.Println(version.Version)
		return nil
	}

	d.Printf(i18n.T("Workflow CLI Version:            %s\n"), version.Version)
	d.Printf(i18n.T("Workflow CLI API Version:        %s\n"), drycc.APIVersion)

	s, err := settings.Load(d.ConfigFile)
	if err != nil {
		return err
	}

	// retrieve version information from drycc controller
	err = s.Client.Healthcheck()

	if err != nil && err != drycc.ErrAPIMismatch {
		return err
	}

	d.Printf(i18n.T("Workflow Controller API Version: %s\n"), s.Client.ControllerAPIVersion)
	return nil
}
