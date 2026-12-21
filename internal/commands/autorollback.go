package commands

import (
	"github.com/drycc/controller-sdk-go/api"
	"github.com/drycc/controller-sdk-go/appsettings"
	"github.com/drycc/workflow-cli/internal/loader"
	"github.com/drycc/workflow-cli/pkg/i18n"
)

// AutorollbackInfo provides information about the status of app autorollback.
func (d *DryccCmd) AutorollbackInfo(appID string) error {
	appID, s, err := loader.LoadAppSettings(d.ConfigFile, appID)
	if err != nil {
		return err
	}

	appSettings, err := appsettings.List(s.Client, appID)
	if d.checkAPICompatibility(s.Client, err) != nil {
		return err
	}

	if appSettings.Autorollback == nil || *appSettings.Autorollback {
		d.Println(i18n.T("Autorollback is enabled."))
	} else {
		d.Println(i18n.T("Autorollback is disabled."))
	}
	return nil
}

// AutorollbackEnable enables an app when deploy failed
func (d *DryccCmd) AutorollbackEnable(appID string) error {
	appID, s, err := loader.LoadAppSettings(d.ConfigFile, appID)
	if err != nil {
		return err
	}

	d.Printf(i18n.T("Enabling autorollback for %s... "), appID)

	quit := progress(d.WOut)
	appSettings := api.AppSettings{Autorollback: api.NewAutorollback()}
	_, err = appsettings.Set(s.Client, appID, appSettings)
	quit <- true
	<-quit

	if err != nil {
		return err
	}

	d.Println(i18n.T("done"))
	return nil
}

// AutorollbackDisable disables an app when deploy failed
func (d *DryccCmd) AutorollbackDisable(appID string) error {
	appID, s, err := loader.LoadAppSettings(d.ConfigFile, appID)
	if err != nil {
		return err
	}

	d.Printf(i18n.T("Disabling autorollback for %s... "), appID)

	quit := progress(d.WOut)
	appSettings := api.AppSettings{Autorollback: api.NewAutorollback()}
	*appSettings.Autorollback = false
	_, err = appsettings.Set(s.Client, appID, appSettings)
	quit <- true
	<-quit

	if err != nil {
		return err
	}

	d.Println(i18n.T("done"))
	return nil
}
