package commands

import (
	"github.com/drycc/controller-sdk-go/api"
	"github.com/drycc/controller-sdk-go/appsettings"
	"github.com/drycc/workflow-cli/internal/loader"
	"github.com/drycc/workflow-cli/pkg/i18n"
)

// RoutingInfo provides information about the status of app routing.
func (d *DryccCmd) RoutingInfo(appID string) error {
	appID, s, err := loader.LoadAppSettings(d.ConfigFile, appID)
	if err != nil {
		return err
	}

	appSettings, err := appsettings.List(s.Client, appID)
	if d.checkAPICompatibility(s.Client, err) != nil {
		return err
	}

	if appSettings.Routable == nil || *appSettings.Routable {
		d.Println(i18n.T("Routing is enabled."))
	} else {
		d.Println(i18n.T("Routing is disabled."))
	}
	return nil
}

// RoutingEnable enables an app from being exposed by the router.
func (d *DryccCmd) RoutingEnable(appID string) error {
	appID, s, err := loader.LoadAppSettings(d.ConfigFile, appID)
	if err != nil {
		return err
	}

	d.Printf(i18n.T("Enabling routing for %s... "), appID)

	quit := progress(d.WOut)
	appSettings := api.AppSettings{Routable: api.NewRoutable()}
	_, err = appsettings.Set(s.Client, appID, appSettings)

	quit <- true
	<-quit

	if err != nil {
		return err
	}

	d.Println(i18n.T("done"))
	return nil
}

// RoutingDisable disables an app from being exposed by the router.
func (d *DryccCmd) RoutingDisable(appID string) error {
	appID, s, err := loader.LoadAppSettings(d.ConfigFile, appID)
	if err != nil {
		return err
	}

	d.Printf(i18n.T("Disabling routing for %s... "), appID)

	quit := progress(d.WOut)
	appSettings := api.AppSettings{Routable: api.NewRoutable()}
	*appSettings.Routable = false
	_, err = appsettings.Set(s.Client, appID, appSettings)

	quit <- true
	<-quit

	if err != nil {
		return err
	}

	d.Println(i18n.T("done"))
	return nil
}
