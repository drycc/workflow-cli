package commands

import (
	"errors"
	"fmt"
	"os"
	"sort"

	"github.com/drycc/controller-sdk-go/addons"
	"github.com/drycc/workflow-cli/internal/loader"
	"github.com/drycc/workflow-cli/pkg/coder"
	"github.com/drycc/workflow-cli/pkg/i18n"
	"github.com/drycc/workflow-cli/pkg/settings"
)

// AddonsList lists addon instances attached to an app.
func (d *DryccCmd) AddonsList(appID string, results int) error {
	appID, s, err := loader.LoadAppSettings(d.ConfigFile, appID)
	if err != nil {
		return err
	}
	if results == defaultLimit {
		results = s.Limit
	}

	instances, count, err := addons.List(s.Client, appID, results)
	if d.checkAPICompatibility(s.Client, err) != nil {
		return err
	}
	if count == 0 {
		d.Println(fmt.Sprintf(i18n.T("No addons found in %s app."), appID))
	} else {
		table := d.getDefaultFormatTable([]string{i18n.T("NAME"), i18n.T("KIND"), i18n.T("PLAN")})
		for _, instance := range instances {
			table.Append([]string{instance.Name, instance.Kind, instance.Plan})
		}
		table.Render()
	}
	return nil
}

// AddonsInfo shows detailed information about an addon instance.
func (d *DryccCmd) AddonsInfo(appID, name string) error {
	appID, s, err := loader.LoadAppSettings(d.ConfigFile, appID)
	if err != nil {
		return err
	}

	info, err := addons.Get(s.Client, appID, name)
	if d.checkAPICompatibility(s.Client, err) != nil {
		return err
	}
	// app is implied by the command context and apply overrides it, so omit it
	info.App = ""

	c := &coder.AddonCoder{Info: info}
	tomlBytes, err := c.Encode()
	if err != nil {
		return err
	}
	d.Println(string(tomlBytes))
	return nil
}

// AddonsConnection shows the connection details for an addon instance.
func (d *DryccCmd) AddonsConnection(appID, name string) error {
	appID, s, err := loader.LoadAppSettings(d.ConfigFile, appID)
	if err != nil {
		return err
	}

	connection, err := addons.Connection(s.Client, appID, name)
	if d.checkAPICompatibility(s.Client, err) != nil {
		return err
	}

	keys := make([]string, 0, len(connection))
	for key := range connection {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	table := d.getDefaultFormatTable([]string{i18n.T("KEY"), i18n.T("VALUE")})
	for _, key := range keys {
		table.Append([]string{key, fmt.Sprintf("%v", connection[key])})
	}
	table.Render()
	return nil
}

// AddonsApply creates or updates an addon instance from a TOML file.
func (d *DryccCmd) AddonsApply(appID, filePath string) error {
	appID, s, err := loader.LoadAppSettings(d.ConfigFile, appID)
	if err != nil {
		return err
	}

	tomlData, err := os.ReadFile(filePath)
	if err != nil {
		return err
	}

	c := &coder.AddonCoder{}
	if err := c.Decode(tomlData); err != nil {
		return fmt.Errorf(i18n.T("invalid addon configuration: %w"), err)
	}
	if c.Name == "" {
		return errors.New(i18n.T("invalid addon configuration: missing name"))
	}
	if c.Request.Kind == "" {
		return errors.New(i18n.T("invalid addon configuration: missing kind"))
	}
	if c.Request.Plan == "" {
		return errors.New(i18n.T("invalid addon configuration: missing plan"))
	}

	d.Printf(i18n.T("Applying addon %s to %s... "), c.Name, appID)

	quit := progress(d.WOut)
	_, err = addons.Upsert(s.Client, appID, c.Name, c.Request)
	quit <- true
	<-quit
	if d.checkAPICompatibility(s.Client, err) != nil {
		return err
	}

	d.Println(i18n.T("done"))
	return nil
}

// AddonsRemove removes an addon instance from an app.
func (d *DryccCmd) AddonsRemove(appID, name string) error {
	appID, s, err := loader.LoadAppSettings(d.ConfigFile, appID)
	if err != nil {
		return err
	}
	d.Printf(i18n.T("Removing addon %s from %s... "), name, appID)

	quit := progress(d.WOut)
	err = addons.Delete(s.Client, appID, name)
	quit <- true
	<-quit
	if d.checkAPICompatibility(s.Client, err) != nil {
		return err
	}

	d.Println(i18n.T("done"))
	return nil
}

// AddonsClassesList lists all addon classes in the catalog.
func (d *DryccCmd) AddonsClassesList(results int) error {
	s, err := settings.Load(d.ConfigFile)
	if err != nil {
		return err
	}
	if results == defaultLimit {
		results = s.Limit
	}

	classes, count, err := addons.ListClasses(s.Client, results)
	if d.checkAPICompatibility(s.Client, err) != nil {
		return err
	}
	if count == 0 {
		d.Println(i18n.T("No addon classes found."))
	} else {
		table := d.getDefaultFormatTable([]string{i18n.T("NAME"), i18n.T("KIND"), i18n.T("DESCRIPTION")})
		for _, class := range classes {
			table.Append([]string{class.Name, class.Kind, class.Description})
		}
		table.Render()
	}
	return nil
}

// AddonsClassesInfo shows detailed information about an addon class.
func (d *DryccCmd) AddonsClassesInfo(name string) error {
	s, err := settings.Load(d.ConfigFile)
	if err != nil {
		return err
	}

	class, err := addons.GetClass(s.Client, name)
	if d.checkAPICompatibility(s.Client, err) != nil {
		return err
	}

	tomlBytes, err := coder.EncodeClass(class)
	if err != nil {
		return err
	}
	d.Println(string(tomlBytes))
	return nil
}
