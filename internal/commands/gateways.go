package commands

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/drycc/controller-sdk-go/api"
	"github.com/drycc/controller-sdk-go/gateways"
	"github.com/drycc/workflow-cli/internal/loader"
	"github.com/drycc/workflow-cli/pkg/coder"
	"github.com/drycc/workflow-cli/pkg/i18n"
)

// GatewaysList lists gateways for the app
func (d *DryccCmd) GatewaysList(appID string, results int) error {
	appID, s, err := loader.LoadAppSettings(d.ConfigFile, appID)
	if err != nil {
		return err
	}
	if results == defaultLimit {
		results = s.Limit
	}

	gateways, count, err := gateways.List(s.Client, appID, results)
	if d.checkAPICompatibility(s.Client, err) != nil {
		return err
	}
	if count == 0 {
		d.Println(fmt.Sprintf(i18n.T("No gateways found in %s app."), appID))
	} else {
		table := d.getDefaultFormatTable([]string{i18n.T("NAME"), i18n.T("PORT"), i18n.T("PROTOCOL"), i18n.T("ADDRESSES")})
		for _, gateway := range gateways {
			addresesStr := parseAddress(gateway.Addresses)
			for _, port := range gateway.Ports {
				table.Append([]string{gateway.Name, fmt.Sprint(port.Port), port.Protocol, addresesStr})
			}
		}
		table.Render()
	}
	return nil
}

// GatewaysInfo shows detailed information about a gateway.
func (d *DryccCmd) GatewaysInfo(appID, name string) error {
	appID, s, err := loader.LoadAppSettings(d.ConfigFile, appID)
	if err != nil {
		return err
	}

	info, err := gateways.Info(s.Client, appID, name)
	if d.checkAPICompatibility(s.Client, err) != nil {
		return err
	}
	// app is implied by the command context and apply overrides it, so omit it
	info.App = ""

	c := &coder.GatewayCoder{Info: info}
	tomlBytes, err := c.Encode()
	if err != nil {
		return err
	}
	d.Println(string(tomlBytes))
	return nil
}

// GatewaysApply applies gateway configuration from a TOML file.
func (d *DryccCmd) GatewaysApply(appID, filePath string) error {
	appID, s, err := loader.LoadAppSettings(d.ConfigFile, appID)
	if err != nil {
		return err
	}

	tomlData, err := os.ReadFile(filePath)
	if err != nil {
		return err
	}

	c := &coder.GatewayCoder{}
	if err := c.Decode(tomlData); err != nil {
		return fmt.Errorf(i18n.T("invalid gateway configuration: %w"), err)
	}
	if c.Request.Name == "" {
		return errors.New(i18n.T("invalid gateway configuration: missing name"))
	}
	req := c.Request

	d.Printf(i18n.T("Applying gateway %s to %s... "), req.Name, appID)

	quit := progress(d.WOut)
	_, err = gateways.Apply(s.Client, appID, req)
	quit <- true
	<-quit
	if d.checkAPICompatibility(s.Client, err) != nil {
		return err
	}

	d.Println(i18n.T("done"))
	return nil
}

// GatewaysRemove removes a gateway from an app.
func (d *DryccCmd) GatewaysRemove(appID, name string) error {
	appID, s, err := loader.LoadAppSettings(d.ConfigFile, appID)
	if err != nil {
		return err
	}
	d.Printf(i18n.T("Removing gateway %s from %s... "), name, appID)

	quit := progress(d.WOut)
	err = gateways.Delete(s.Client, appID, name)
	quit <- true
	<-quit
	if d.checkAPICompatibility(s.Client, err) != nil {
		return err
	}

	d.Println(i18n.T("done"))
	return nil
}

func parseAddress(addresses []api.Address) string {
	var addresList []string
	for _, address := range addresses {
		addresList = append(addresList, address.Value)
	}
	addresStr := strings.Join(addresList, ",")
	return addresStr
}
