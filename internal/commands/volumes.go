package commands

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"regexp"
	"time"

	"github.com/drycc/controller-sdk-go/api"
	"github.com/drycc/controller-sdk-go/volumes"
	"github.com/drycc/workflow-cli/internal/loader"
	"github.com/drycc/workflow-cli/pkg/coder"
	"github.com/drycc/workflow-cli/pkg/i18n"
)

// VolumesList list volumes in the application
func (d *DryccCmd) VolumesList(appID string, results int) error {
	appID, s, err := loader.LoadAppSettings(d.ConfigFile, appID)
	if err != nil {
		return err
	}

	if results == defaultLimit {
		results = s.Limit
	}
	volumes, count, err := volumes.List(s.Client, appID, results)
	if d.checkAPICompatibility(s.Client, err) != nil {
		return err
	}

	if count == 0 {
		d.Println(i18n.T("Could not find any volume."))
	} else {
		printVolumes(d, volumes)
	}
	return nil
}

// VolumesInfo get volume in the application
func (d *DryccCmd) VolumesInfo(appID, name string) error {
	appID, s, err := loader.LoadAppSettings(d.ConfigFile, appID)
	if err != nil {
		return err
	}

	volume, err := volumes.Get(s.Client, appID, name)
	if d.checkAPICompatibility(s.Client, err) != nil {
		return err
	}
	table := d.getDefaultFormatTable([]string{})
	table.Append([]string{i18n.T("UUID:"), volume.UUID})
	table.Append([]string{i18n.T("Name:"), volume.Name})
	table.Append([]string{i18n.T("Type:"), volume.Type})
	// table append path
	table.Append([]string{i18n.T("Path:")})
	path, err := coder.MarshalTOML(volume.Path)
	if err != nil {
		return err
	}
	table.Append([]string{"", string(path)})
	// table append parameters
	table.Append([]string{i18n.T("Parameters:")})
	parameters, err := coder.MarshalTOML(volume.Parameters)
	if err != nil {
		return err
	}
	table.Append([]string{"", string(parameters)})
	table.Append([]string{i18n.T("Created: "), d.formatTime(volume.Created)})
	table.Append([]string{i18n.T("Updated: "), d.formatTime(volume.Updated)})
	table.Render()
	return nil
}

// VolumesCreate create a volume for the application
func (d *DryccCmd) VolumesCreate(appID, name, vType, size string, parameters map[string]any) error {
	appID, s, err := loader.LoadAppSettings(d.ConfigFile, appID)
	if err != nil {
		return err
	}
	regex := regexp.MustCompile("^([1-9][0-9]*[gG])$")
	if !regex.MatchString(size) {
		return fmt.Errorf(i18n.T(`%s doesn't fit format #unit
Examples: 2G 2g`), size)
	}

	d.Printf(i18n.T("Creating %s to %s... "), name, appID)

	quit := progress(d.WOut)
	volume := api.Volume{
		Name:       name,
		Size:       size,
		Type:       vType,
		Parameters: parameters,
	}
	_, err = volumes.Create(s.Client, appID, volume)
	quit <- true
	<-quit
	if d.checkAPICompatibility(s.Client, err) != nil {
		return err
	}

	d.Println(i18n.T("done"))
	return nil
}

// VolumesExpand create a volume for the application
func (d *DryccCmd) VolumesExpand(appID, name, size string) error {
	appID, s, err := loader.LoadAppSettings(d.ConfigFile, appID)
	if err != nil {
		return err
	}
	regex := regexp.MustCompile("^([1-9][0-9]*[gG])$")
	if !regex.MatchString(size) {
		return fmt.Errorf(i18n.T(`%s doesn't fit format #unit
Examples: 2G 2g`), size)
	}

	d.Printf(i18n.T("Expand %s to %s... "), name, appID)

	quit := progress(d.WOut)
	volume := api.Volume{
		Name: name,
		Size: size,
	}
	_, err = volumes.Expand(s.Client, appID, volume)
	quit <- true
	<-quit
	if d.checkAPICompatibility(s.Client, err) != nil {
		return err
	}

	d.Println(i18n.T("done"))
	return nil
}

// VolumesDelete delete a volume from the application
func (d *DryccCmd) VolumesDelete(appID, name string) error {
	appID, s, err := loader.LoadAppSettings(d.ConfigFile, appID)
	if err != nil {
		return err
	}

	d.Printf(i18n.T("Deleting %s from %s... "), name, appID)

	quit := progress(d.WOut)
	err = volumes.Delete(s.Client, appID, name)
	quit <- true
	<-quit
	if d.checkAPICompatibility(s.Client, err) != nil {
		return err
	}

	d.Println(i18n.T("done"))
	return nil
}

// VolumesServe Serve serves an app's volume.
func (d *DryccCmd) VolumesServe(appID, name string) error {
	appID, s, err := loader.LoadAppSettings(d.ConfigFile, appID)
	if err != nil {
		return err
	}
	parent, cancel := context.WithCancel(context.Background())
	defer cancel()

	d.Print(i18n.T("Starting WebDAV file access service "))
	quit := progress(d.WOut)
	ctx, filer, err := volumes.Serve(parent, s.Client, appID, name)
	quit <- true
	<-quit
	if err != nil {
		return err
	}

	d.Print("\n\n")
	table := d.getDefaultFormatTable([]string{})
	table.Append([]string{i18n.T("Endpoint:"), filer["endpoint"]})
	table.Append([]string{i18n.T("Username:"), filer["username"]})
	table.Append([]string{i18n.T("Password:"), filer["password"]})
	table.Render()
	d.Print("\n")

	signalChan := make(chan os.Signal, 1)
	signal.Notify(signalChan, os.Interrupt)
	d.Printf(i18n.T("WebDAV service for volume %s is running. Press Ctrl+C to stop.\n"), name)
	for {
		select {
		case <-signalChan:
			return nil
		case <-ctx.Done():
			return nil
		default:
			time.Sleep(2 * time.Second)
		}
	}
}

// VolumesMount mount a volume to process of the application
func (d *DryccCmd) VolumesMount(appID string, name string, volumeVars []string) error {
	appID, s, err := loader.LoadAppSettings(d.ConfigFile, appID)
	if err != nil {
		return err
	}

	volumeMap, err := parseVolume(volumeVars)
	if err != nil {
		return err
	}

	d.Print(i18n.T("Mounting volume... "))

	quit := progress(d.WOut)
	volumeObj := api.Volume{Path: volumeMap}
	_, err = volumes.Mount(s.Client, appID, name, volumeObj)
	quit <- true
	<-quit
	if d.checkAPICompatibility(s.Client, err) != nil {
		return err
	}

	d.Print(i18n.T("done\n"))
	d.Print(i18n.T("The pods should be restart, please check the pods up or not.\n"))

	return nil
}

// VolumesUnmount unmount a volume from process of the application
func (d *DryccCmd) VolumesUnmount(appID string, name string, volumeVars []string) error {
	appID, s, err := loader.LoadAppSettings(d.ConfigFile, appID)
	if err != nil {
		return err
	}

	valuesMap := make(map[string]any)
	for _, volumeVar := range volumeVars {
		valuesMap[volumeVar] = nil
	}

	d.Print(i18n.T("Unmounting volume... "))

	quit := progress(d.WOut)
	volumeObj := api.Volume{Path: valuesMap}
	_, err = volumes.Mount(s.Client, appID, name, volumeObj)
	quit <- true
	<-quit
	if d.checkAPICompatibility(s.Client, err) != nil {
		return err
	}

	d.Print(i18n.T("done\n"))
	d.Print(i18n.T("The pods should be restart, please check the pods up or not.\n"))

	return nil
}

func parseVolume(volumeVars []string) (map[string]any, error) {
	volumeMap := make(map[string]any)
	regex := regexp.MustCompile(`^([a-z0-9]+(?:-[a-z0-9]+)*)=(\/([\w]+[\w-]*\/?)+)$`)
	for _, volume := range volumeVars {
		if regex.MatchString(volume) {
			captures := regex.FindStringSubmatch(volume)
			volumeMap[captures[1]] = captures[2]
		} else {
			return nil, fmt.Errorf(i18n.T("'%s' does not match the pattern 'key=var', ex: MODE=test"), volume)
		}
	}

	return volumeMap, nil
}

// printVolumes format volume data
func printVolumes(d *DryccCmd, volumes api.Volumes) {
	table := d.getDefaultFormatTable([]string{i18n.T("NAME"), i18n.T("TYPE"), i18n.T("PTYPE"), i18n.T("PATH"), i18n.T("SIZE")})
	for _, volume := range volumes {
		if len(volume.Path) > 0 {
			for _, key := range *sortKeys(volume.Path) {
				table.Append([]string{volume.Name, volume.Type, key, fmt.Sprintf("%v", volume.Path[key]), volume.Size})
			}
		} else {
			table.Append([]string{volume.Name, volume.Type, "", "", volume.Size})
		}
	}
	table.Render()
}
