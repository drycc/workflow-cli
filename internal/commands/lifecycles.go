package commands

import (
	"fmt"

	"github.com/drycc/controller-sdk-go/api"
	"github.com/drycc/controller-sdk-go/config"
	"github.com/drycc/workflow-cli/internal/loader"
	"github.com/drycc/workflow-cli/pkg/i18n"
)

func getLifecycleHandlerString(ptype, handler, signal string, lifecycleHandler *api.LifecycleHandler) string {
	if lifecycleHandler.Exec != nil {
		return fmt.Sprintf("%s %s exec %v %s", handler, ptype, lifecycleHandler.Exec.Command, signal)
	} else if lifecycleHandler.Sleep != nil {
		return fmt.Sprintf("%s %s sleep %v %s", handler, ptype, lifecycleHandler.Sleep, signal)
	} else if lifecycleHandler.TCPSocket != nil {
		return fmt.Sprintf("%s %s tcp-socket port=%v %s", handler, ptype, lifecycleHandler.TCPSocket.Port, signal)
	} else if lifecycleHandler.HTTPGet != nil {
		return fmt.Sprintf(
			"%s %s http-get headers=%v path=%s port=%d %s",
			handler,
			ptype,
			lifecycleHandler.HTTPGet.HTTPHeaders,
			lifecycleHandler.HTTPGet.Path,
			lifecycleHandler.HTTPGet.Port,
			signal,
		)
	}
	return ""
}

// LifecyclesList lists an app's lifecycles.
func (d *DryccCmd) LifecyclesList(appID, ptype string, version int) error {
	appID, s, err := loader.LoadAppSettings(d.ConfigFile, appID)
	if err != nil {
		return err
	}

	config, err := config.List(s.Client, appID, version)
	if d.checkAPICompatibility(s.Client, err) != nil {
		return err
	}
	if len(config.Lifecycle) == 0 {
		d.Println(fmt.Sprintf(i18n.T("No lifecycle found in %s app."), appID))
		return nil
	}

	ptypes := []string{}
	if ptype != "" {
		ptypes = append(ptypes, ptype)
	} else {
		for ptype := range config.Lifecycle {
			ptypes = append(ptypes, ptype)
		}
	}

	table := d.getDefaultFormatTable([]string{})
	table.Append([]string{i18n.T("App:"), config.App})
	table.Append([]string{i18n.T("UUID:"), config.UUID})
	table.Append([]string{i18n.T("Created:"), d.formatTime(config.Created)})
	table.Append([]string{i18n.T("Updated:"), d.formatTime(config.Updated)})
	table.Append([]string{i18n.T("Lifecycle:")})
	for _, ptype := range sortPtypes(ptypes) {
		if lifecycle, ok := config.Lifecycle[ptype]; ok {
			if lifecycle.StopSignal != "" {
				table.Append([]string{"", fmt.Sprintf("stop_signal=%s", lifecycle.StopSignal)})
			}
			if lifecycle.PostStart != nil {
				table.Append([]string{"", getLifecycleHandlerString(ptype, "post_start", lifecycle.StopSignal, *lifecycle.PostStart)})
			}
			if lifecycle.PreStop != nil {
				table.Append([]string{"", getLifecycleHandlerString(ptype, "pre_stop", lifecycle.StopSignal, *lifecycle.PreStop)})
			}
		}
	}
	table.Render()

	return nil
}

// LifecyclesSet sets an app's lifecycle.
func (d *DryccCmd) LifecyclesSet(appID, ptype string, lifecycle *api.Lifecycle) error {
	appID, s, err := loader.LoadAppSettings(d.ConfigFile, appID)
	if err != nil {
		return err
	}

	d.Print(i18n.T("Applying lifecycle... "))

	quit := progress(d.WOut)
	configObj := api.Config{Lifecycle: make(map[string]*api.Lifecycle)}
	configObj.Lifecycle[ptype] = lifecycle

	_, err = config.Set(s.Client, appID, configObj, true)
	quit <- true
	<-quit
	if d.checkAPICompatibility(s.Client, err) != nil {
		return err
	}

	d.Print(i18n.T("done\n\n"))

	return d.LifecyclesList(appID, ptype, -1)
}

// LifecyclesUnset removes an app's lifecycle.
func (d *DryccCmd) LifecyclesUnset(appID, ptype string, handlers []string) error {
	appID, s, err := loader.LoadAppSettings(d.ConfigFile, appID)
	if err != nil {
		return err
	}

	d.Print(i18n.T("Applying lifecycle... "))

	quit := progress(d.WOut)

	configObj := api.Config{Lifecycle: make(map[string]*api.Lifecycle)}
	lifecycle := &api.Lifecycle{}
	var nullLifecycleHandler *api.LifecycleHandler
	for _, handler := range handlers {
		switch handler {
		case "post_start":
			lifecycle.PostStart = &nullLifecycleHandler
		case "pre_stop":
			lifecycle.PreStop = &nullLifecycleHandler
		default:
			return fmt.Errorf(i18n.T("unknown lifecycle handler: %s"), handler)
		}
	}
	configObj.Lifecycle[ptype] = lifecycle

	_, err = config.Set(s.Client, appID, configObj, true)
	quit <- true
	<-quit
	if d.checkAPICompatibility(s.Client, err) != nil {
		return err
	}

	d.Print(i18n.T("done\n\n"))

	return d.LifecyclesList(appID, ptype, -1)
}
