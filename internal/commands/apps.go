// Package commands provides implementations for Drycc CLI commands.
package commands

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/drycc/controller-sdk-go/api"
	"github.com/drycc/controller-sdk-go/apps"
	"github.com/drycc/controller-sdk-go/appsettings"
	"github.com/drycc/controller-sdk-go/domains"
	"github.com/drycc/controller-sdk-go/ps"
	"github.com/drycc/workflow-cli/internal/loader"
	"github.com/drycc/workflow-cli/pkg/git"
	"github.com/drycc/workflow-cli/pkg/i18n"
	"github.com/drycc/workflow-cli/pkg/settings"
	"github.com/drycc/workflow-cli/pkg/webbrowser"
)

// AppCreate creates an app.
func (d *DryccCmd) AppCreate(id, remote string, noRemote bool) error {
	workspace, s, err := loader.LoadWorkspace(d.ConfigFile)
	if err != nil {
		return err
	}

	d.Print(i18n.T("Creating Application... "))
	quit := progress(d.WOut)
	app, err := apps.New(s.Client, id, workspace)

	quit <- true
	<-quit

	if d.checkAPICompatibility(s.Client, err) != nil {
		return err
	}

	d.Printf(i18n.T("done, created %s\n"), app.ID)

	if !noRemote {
		if err = git.CreateRemote(git.DefaultCmd, s.Client.ControllerURL.Host, remote, app.ID); err != nil {
			if strings.Contains(err.Error(), fmt.Sprintf("error: remote %s already exists.", remote)) {
				return fmt.Errorf(i18n.T("A git remote with the name %s already exists. To overwrite this remote run:\ndrycc git remote --force --remote %s --app %s"), remote, remote, app.ID)
			}
			return err
		}

		d.Printf(i18n.T("Git remote %s successfully created for app %s.\n"), remote, app.ID)
	}

	if noRemote {
		d.Printf(i18n.T("If you want to add a git remote for this app later, use `drycc git remote -a %s`\n"), app.ID)
	}

	return nil
}

// AppsList lists apps on the Drycc controller.
func (d *DryccCmd) AppsList(results int) error {
	workspace, s, err := loader.LoadWorkspace(d.ConfigFile)
	if err != nil {
		return err
	}

	if results == defaultLimit {
		results = s.Limit
	}

	apps, count, err := apps.List(s.Client, workspace, results)
	if d.checkAPICompatibility(s.Client, err) != nil {
		return err
	}
	if count > 0 {
		table := d.getDefaultFormatTable([]string{i18n.T("ID"), i18n.T("WORKSPACE"), i18n.T("CREATED"), i18n.T("UPDATED")})
		for _, app := range apps {
			table.Append([]string{
				app.ID,
				app.Workspace,
				d.formatTime(app.Created),
				d.formatTime(app.Updated),
			})
		}
		table.Render()
	} else {
		d.Println(i18n.T("No apps found."))
	}
	return nil
}

// AppInfo prints info about app.
func (d *DryccCmd) AppInfo(appID string) error {
	appID, s, err := loader.LoadAppSettings(d.ConfigFile, appID)
	if err != nil {
		return err
	}

	app, err := apps.Get(s.Client, appID)
	if d.checkAPICompatibility(s.Client, err) != nil {
		return err
	}

	url, err := d.appURL(s, appID)
	if err != nil {
		return err
	}

	table := d.getDefaultFormatTable([]string{})
	table.Append([]string{i18n.T("App:"), app.ID})
	table.Append([]string{i18n.T("URL:"), url})
	table.Append([]string{i18n.T("UUID:"), app.UUID})
	if app.UID != 0 {
		table.Append([]string{i18n.T("UID:"), fmt.Sprintf("%d", app.UID)})
	}
	table.Append([]string{i18n.T("Workspace:"), app.Workspace})
	table.Append([]string{i18n.T("Created:"), d.formatTime(app.Created)})
	table.Append([]string{i18n.T("Updated:"), d.formatTime(app.Updated)})

	// print the app processes
	processes, _, err := ps.List(s.Client, appID, defaultLimit)
	if d.checkAPICompatibility(s.Client, err) != nil {
		return err
	}

	if len(processes) > 0 {
		table.Append([]string{i18n.T("Processes:")})
		for index, process := range processes {
			table.Append([]string{"", i18n.T("Name:"), process.Name})
			table.Append([]string{"", i18n.T("Release:"), process.Release})
			table.Append([]string{"", i18n.T("State:"), process.State})
			table.Append([]string{"", i18n.T("Ptype:"), process.Type})
			table.Append([]string{"", i18n.T("Started:"), d.formatTime(process.Started)})
			if len(processes) > index+1 {
				table.Append([]string{""})
			}
		}
	} else {
		table.Append([]string{i18n.T("Processes:"), safeGetString("")})
	}

	domains, _, err := domains.List(s.Client, appID, defaultLimit)
	if d.checkAPICompatibility(s.Client, err) != nil {
		return err
	}
	if len(domains) > 0 {
		table.Append([]string{i18n.T("Domains:")})
		for index, domain := range domains {
			table.Append([]string{"", i18n.T("Domain:"), domain.Domain})
			table.Append([]string{"", i18n.T("Created:"), d.formatTime(domain.Created)})
			table.Append([]string{"", i18n.T("Updated:"), d.formatTime(domain.Updated)})
			if len(domains) > index+1 {
				table.Append([]string{""})
			}
		}
	} else {
		table.Append([]string{i18n.T("Domains:"), safeGetString("")})
	}

	appSettings, err := appsettings.List(s.Client, appID)
	if d.checkAPICompatibility(s.Client, err) != nil {
		return err
	}
	if len(appSettings.Label) > 0 {
		table.Append([]string{i18n.T("Labels:")})
		for index, label := range *sortKeys(appSettings.Label) {
			table.Append([]string{"", i18n.T("Key:"), label})
			table.Append([]string{"", i18n.T("Value:"), fmt.Sprintf("%v", appSettings.Label[label])})
			if len(appSettings.Label) > index+1 {
				table.Append([]string{""})
			}
		}
	} else {
		table.Append([]string{i18n.T("Labels:"), safeGetString("")})
	}
	table.Render()
	return nil
}

// AppQuota prints an app's resource quota and current usage.
func (d *DryccCmd) AppQuota(appID string) error {
	appID, s, err := loader.LoadAppSettings(d.ConfigFile, appID)
	if err != nil {
		return err
	}

	quota, err := apps.Quota(s.Client, appID)
	if d.checkAPICompatibility(s.Client, err) != nil {
		return err
	}

	d.Printf(i18n.T("Name: %s\n\n"), quota.Name)

	resources := make([]string, 0, len(quota.Hard))
	for resource := range quota.Hard {
		resources = append(resources, resource)
	}
	sort.Strings(resources)

	table := d.getDefaultFormatTable([]string{i18n.T("RESOURCE"), i18n.T("HARD"), i18n.T("USED")})
	for _, resource := range resources {
		table.Append([]string{
			resource,
			quota.Hard[resource],
			safeGetString(quota.Used[resource]),
		})
	}
	table.Render()
	return nil
}

// AppOpen opens an app in the default webbrowser.
func (d *DryccCmd) AppOpen(appID string) error {
	appID, s, err := loader.LoadAppSettings(d.ConfigFile, appID)
	if err != nil {
		return err
	}

	u, err := d.appURL(s, appID)
	if err != nil {
		return err
	}

	if u == "" {
		return fmt.Errorf(i18n.T("no domain assigned to %s"), appID)
	}

	if !strings.HasPrefix(u, "http://") && !strings.HasPrefix(u, "https://") {
		u = "http://" + u
	}

	return webbrowser.Webbrowser(u)
}

// AppRun runs a one time command in the app.
func (d *DryccCmd) AppRun(appID, command string, volumeVars []string, timeout, expires uint32) error {
	appID, s, err := loader.LoadAppSettings(d.ConfigFile, appID)
	if err != nil {
		return err
	}

	d.Printf(i18n.T("Running '%s'...\n"), command)
	volumeMap, err := parseMount(volumeVars)
	if d.checkAPICompatibility(s.Client, err) != nil {
		return err
	}

	if err := apps.Run(s.Client, appID, command, volumeMap, timeout, expires); d.checkAPICompatibility(s.Client, err) != nil {
		return err
	}
	return nil
}

func parseMount(volumeVars []string) (map[string]any, error) {
	volumeMap := make(map[string]any)

	regex := regexp.MustCompile(`^([A-z_]+[A-z0-9_]*):([\s\S]*)$`)
	for _, volume := range volumeVars {
		if regex.MatchString(volume) {
			captures := regex.FindStringSubmatch(volume)
			volumeMap[captures[1]] = captures[2]
		} else {
			return nil, fmt.Errorf(i18n.T("'%s' does not match the pattern 'key:var', ex: MODE:test"), volume)
		}
	}
	return volumeMap, nil
}

// AppArchive archives an app.
func (d *DryccCmd) AppArchive(appID string) error {
	appID, s, err := loader.LoadAppSettings(d.ConfigFile, appID)
	if err != nil {
		return err
	}

	d.Printf(i18n.T("Archiving %s... "), appID)
	quit := progress(d.WOut)
	err = apps.Archive(s.Client, appID)
	quit <- true
	<-quit

	if d.checkAPICompatibility(s.Client, err) != nil {
		return err
	}

	d.Println(i18n.T("done"))
	return nil
}

// AppUnarchive unarchives an app.
func (d *DryccCmd) AppUnarchive(appID string) error {
	appID, s, err := loader.LoadAppSettings(d.ConfigFile, appID)
	if err != nil {
		return err
	}

	d.Printf(i18n.T("Unarchiving %s... "), appID)
	quit := progress(d.WOut)
	err = apps.Unarchive(s.Client, appID)
	quit <- true
	<-quit

	if d.checkAPICompatibility(s.Client, err) != nil {
		return err
	}

	d.Println(i18n.T("done"))
	return nil
}

// AppDestroy destroys an app.
func (d *DryccCmd) AppDestroy(appID, confirm string) error {
	gitSession := false

	s, err := settings.Load(d.ConfigFile)
	if err != nil {
		return err
	}

	if appID == "" {
		appID, err = git.DetectAppName(git.DefaultCmd, s.Client.ControllerURL.Host)
		if err != nil {
			return err
		}

		gitSession = true
	}

	if confirm == "" {
		d.Printf(i18n.T(` !    WARNING: Potentially Destructive Action
 !    This command will destroy the application: %s
 !    To proceed, type "%s" or re-run this command with --confirm=%s

> `), appID, appID, appID)

		fmt.Scanln(&confirm)
	}

	if confirm != appID {
		return fmt.Errorf(i18n.T("app %s does not match confirm %s, aborting"), appID, confirm)
	}

	startTime := time.Now()
	d.Printf(i18n.T("Destroying %s...\n"), appID)

	if err = apps.Delete(s.Client, appID); d.checkAPICompatibility(s.Client, err) != nil {
		return err
	}

	d.Printf(i18n.T("done in %ds\n"), int(time.Since(startTime).Seconds()))

	if gitSession {
		return d.GitRemove(appID)
	}

	return nil
}

// AppTransfer transfers app to another workspace.
func (d *DryccCmd) AppTransfer(appID, workspace string) error {
	appID, s, err := loader.LoadAppSettings(d.ConfigFile, appID)
	if err != nil {
		return err
	}

	d.Printf(i18n.T("Transferring %s to %s... "), appID, workspace)

	err = apps.Transfer(s.Client, appID, workspace)
	if d.checkAPICompatibility(s.Client, err) != nil {
		return err
	}

	d.Println(i18n.T("done"))

	return nil
}

// appURL grabs the first domain an app has and returns this.
func (d *DryccCmd) appURL(s *settings.Settings, appID string) (string, error) {
	domains, _, err := domains.List(s.Client, appID, 1)
	if d.checkAPICompatibility(s.Client, err) != nil {
		return "", err
	}
	for _, domain := range domains {
		if domain.Ptype == api.PtypeWeb {
			return domain.Domain, nil
		}
	}
	return "", nil
}
