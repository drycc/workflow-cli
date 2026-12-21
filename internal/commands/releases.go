package commands

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/drycc/controller-sdk-go/releases"
	"github.com/drycc/workflow-cli/internal/loader"
	"github.com/drycc/workflow-cli/pkg/i18n"
)

// ReleasesList lists an app's releases.
func (d *DryccCmd) ReleasesList(appID string, targets []string, results int) error {
	appID, s, err := loader.LoadAppSettings(d.ConfigFile, appID)
	if err != nil {
		return err
	}

	if results == defaultLimit {
		results = s.Limit
	}
	ptypes := strings.Join(targets, ",")
	releases, count, err := releases.List(s.Client, appID, ptypes, results)
	if d.checkAPICompatibility(s.Client, err) != nil {
		return err
	}
	if count == 0 {
		d.Println(fmt.Sprintf(i18n.T("No releases found in %s app."), appID))
	} else {
		table := d.getDefaultFormatTable([]string{i18n.T("STATE"), i18n.T("VERSION"), i18n.T("CREATED"), i18n.T("SUMMARY")})
		for _, r := range releases {
			summary := r.Summary
			if len(summary) > 64 {
				summary = fmt.Sprintf("%s[...]", summary[:64])
			}
			table.Append([]string{r.State, fmt.Sprintf("v%d", r.Version), d.formatTime(r.Created), summary})
		}
		table.Render()
	}
	return nil
}

// ReleasesInfo prints info about a specific release.
func (d *DryccCmd) ReleasesInfo(appID string, version int) error {
	appID, s, err := loader.LoadAppSettings(d.ConfigFile, appID)
	if err != nil {
		return err
	}

	r, err := releases.Get(s.Client, appID, version)
	if d.checkAPICompatibility(s.Client, err) != nil {
		return err
	}
	table := d.getDefaultFormatTable([]string{})
	table.Append([]string{i18n.T("App:"), r.App})
	table.Append([]string{i18n.T("UUID:"), r.UUID})
	table.Append([]string{i18n.T("State:"), r.State})
	table.Append([]string{i18n.T("Build:"), r.Build})
	table.Append([]string{i18n.T("Config:"), r.Config})
	table.Append([]string{i18n.T("Created:"), d.formatTime(r.Created)})
	table.Append([]string{i18n.T("Updated:"), d.formatTime(r.Updated)})
	table.Append([]string{i18n.T("Summary:"), d.wrapString(r.Summary)})
	if r.Exception != "" {
		table.Append([]string{i18n.T("Exception:"), d.wrapString(r.Exception)})
	}
	table.Append([]string{i18n.T("Version:"), fmt.Sprintf("v%v", r.Version)})
	table.Render()
	// Conditions
	if len(r.Conditions) != 0 {
		// table event
		te := d.getDefaultFormatTable([]string{})
		te.Append([]string{i18n.T("Conditions:")})
		for _, c := range r.Conditions {
			ptypes := i18n.T("<none>")
			if len(c.Ptypes) != 0 {
				ptypes = strings.Join(c.Ptypes, ",")
			}
			exception := i18n.T("<none>")
			if c.Exception != "" {
				exception = c.Exception
			}
			te.Append([]string{d.indentString(i18n.T("- created:"), 2), d.formatTime(c.Created)})
			te.Append([]string{d.indentString(i18n.T("state:"), 4), c.State})
			te.Append([]string{d.indentString(i18n.T("action:"), 4), c.Action})
			te.Append([]string{d.indentString(i18n.T("ptypes:"), 4), d.wrapString(ptypes)})
			te.Append([]string{d.indentString(i18n.T("exception:"), 4), d.wrapString(exception)})
		}
		te.Render()
	}
	return nil
}

// ReleasesDeploy force deploy lastest release.
func (d *DryccCmd) ReleasesDeploy(appID string, targets []string, force bool, confirm string) error {
	appID, s, err := loader.LoadAppSettings(d.ConfigFile, appID)
	if err != nil {
		return err
	}
	if len(targets) == 0 && (confirm == "" || confirm != "yes") {
		d.Print(i18n.T(` !    WARNING: Potentially Deploy Action
 !    This command will deploy all processes of the application ptype
 !    To proceed, type "yes" !

> `))

		fmt.Scanln(&confirm)
		if confirm != "yes" {
			return errors.New(i18n.T("cancel the deploy action"))
		}
	}
	d.Printf(i18n.T("Deploying process types... but first, %s!\n"), drinkOfChoice())
	startTime := time.Now()
	quit := progress(d.WOut)
	ptypes := strings.Join(targets, ",")
	targetMap := map[string]any{
		"ptypes": ptypes,
		"force":  force,
	}
	err = releases.Deploy(s.Client, appID, targetMap)
	quit <- true
	<-quit
	if err != nil {
		return err
	}

	d.Printf(i18n.T("done in %ds\n"), int(time.Since(startTime).Seconds()))
	return nil
}

// ReleasesRollback rolls an app back to a previous release.
func (d *DryccCmd) ReleasesRollback(appID string, targets []string, version int) error {
	appID, s, err := loader.LoadAppSettings(d.ConfigFile, appID)
	if err != nil {
		return err
	}
	ptypes := strings.Join(targets, ",")
	if version == -1 {
		d.Print(i18n.T("Rolling back one release... "))
	} else {
		d.Printf(i18n.T("Rolling back to v%d... "), version)
	}

	quit := progress(d.WOut)
	newVersion, err := releases.Rollback(s.Client, appID, ptypes, version)
	quit <- true
	<-quit
	if d.checkAPICompatibility(s.Client, err) != nil {
		return err
	}

	d.Printf(i18n.T("done, v%d\n"), newVersion)

	return nil
}
