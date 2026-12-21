package commands

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/drycc/controller-sdk-go/api"
	"github.com/drycc/controller-sdk-go/events"
	"github.com/drycc/controller-sdk-go/pts"
	"github.com/drycc/workflow-cli/internal/loader"
	"github.com/drycc/workflow-cli/pkg/i18n"
)

// PtsList lists an app's processes.
func (d *DryccCmd) PtsList(appID string, results int) error {
	appID, s, err := loader.LoadAppSettings(d.ConfigFile, appID)
	if err != nil {
		return err
	}

	if results == defaultLimit {
		results = s.Limit
	}

	ptypes, _, err := pts.List(s.Client, appID, results)
	if d.checkAPICompatibility(s.Client, err) != nil {
		return err
	}

	printProcessTypes(d, appID, ptypes)

	return nil
}

// PtsDescribe describe an app's processes.
func (d *DryccCmd) PtsDescribe(appID, ptype string) error {
	appID, s, err := loader.LoadAppSettings(d.ConfigFile, appID)
	if err != nil {
		return err
	}

	ptypeStates, _, err := pts.Describe(s.Client, appID, ptype, 1000)
	if d.checkAPICompatibility(s.Client, err) != nil {
		return err
	}
	events, _, err := events.ListPtypeEvents(s.Client, appID, ptype, 1000)
	if err != nil {
		return err
	}
	printProcessTypeDetail(d, ptypeStates, events)
	return nil
}

// PtsScale scales an app's processes.
func (d *DryccCmd) PtsScale(appID string, targets []string) error {
	appID, s, err := loader.LoadAppSettings(d.ConfigFile, appID)
	if err != nil {
		return err
	}

	targetMap, err := parsePtsTargets(targets)
	if err != nil {
		return err
	}

	d.Printf(i18n.T("Scaling process types... but first, %s!\n"), drinkOfChoice())
	startTime := time.Now()
	quit := progress(d.WOut)

	err = pts.Scale(s.Client, appID, targetMap)
	quit <- true
	<-quit
	if d.checkAPICompatibility(s.Client, err) != nil {
		return err
	}

	d.Printf(i18n.T("done in %ds\n"), int(time.Since(startTime).Seconds()))

	return nil
}

// PtsRestart restarts an app's processes.
func (d *DryccCmd) PtsRestart(appID string, targets []string, confirm string) error {
	appID, s, err := loader.LoadAppSettings(d.ConfigFile, appID)
	if err != nil {
		return err
	}
	if len(targets) == 0 && (confirm == "" || confirm != "yes") {
		d.Print(i18n.T(` !    WARNING: Potentially Restart Action
 !    This command will restart all processes of the application ptype
 !    To proceed, type "yes" !

> `))

		fmt.Scanln(&confirm)
		if confirm != "yes" {
			return errors.New(i18n.T("cancel the restart action"))
		}
	}
	d.Printf(i18n.T("Restarting process types... but first, %s!\n"), drinkOfChoice())
	startTime := time.Now()
	quit := progress(d.WOut)
	ptypes := strings.Join(targets, ",")
	targetMap := map[string]string{
		"ptypes": ptypes,
	}
	err = pts.Restart(s.Client, appID, targetMap)
	quit <- true
	<-quit
	if err != nil {
		return err
	}

	d.Printf(i18n.T("done in %ds\n"), int(time.Since(startTime).Seconds()))
	return nil
}

// PtsClean cleans process types that are not used.
func (d *DryccCmd) PtsClean(appID string, targets []string) error {
	appID, s, err := loader.LoadAppSettings(d.ConfigFile, appID)
	if err != nil {
		return err
	}
	d.Printf(i18n.T("Cleaning process types... but first, %s!\n"), drinkOfChoice())
	startTime := time.Now()
	quit := progress(d.WOut)
	ptypes := strings.Join(targets, ",")
	targetMap := map[string]string{
		"ptypes": ptypes,
	}
	err = pts.Clean(s.Client, appID, targetMap)
	quit <- true
	<-quit
	if err != nil {
		return err
	}

	d.Printf(i18n.T("done in %ds\n"), int(time.Since(startTime).Seconds()))
	return nil
}

func printProcessTypes(d *DryccCmd, appID string, ptypes api.Ptypes) {
	pts := pts.ByType(ptypes)

	if len(pts) == 0 {
		d.Println(fmt.Sprintf(i18n.T("No processes found in %s app."), appID))
	} else {
		table := d.getDefaultFormatTable([]string{i18n.T("NAME"), i18n.T("RELEASE"), i18n.T("READY"), i18n.T("UP-TO-DATE"), i18n.T("AVAILABLE"), i18n.T("STARTED"), i18n.T("GARBAGE")})
		for _, pt := range pts {
			table.Append([]string{
				pt.Name,
				pt.Release,
				pt.Ready,
				fmt.Sprintf("%v", pt.UpToDate),
				fmt.Sprintf("%v", pt.AvailableReplicas),
				d.formatTime(pt.Started),
				fmt.Sprintf("%t", pt.Garbage),
			})
		}
		table.Render()
	}
}

func printProcessTypeDetail(d *DryccCmd, ptypeStates api.PtypeStates, events api.AppEvents) {
	// table process type
	tpt := d.getDefaultFormatTable([]string{})
	for _, ptypeState := range ptypeStates {
		tpt.Append([]string{i18n.T("Container:"), ptypeState.Container})
		tpt.Append([]string{i18n.T("Image:"), ptypeState.Image})
		if len(ptypeState.Command) != 0 {
			tpt.Append([]string{i18n.T("Command:")})
			for _, command := range ptypeState.Command {
				tpt.Append([]string{"", fmt.Sprintf("- %v", command)})
			}
		}
		if len(ptypeState.Args) != 0 {
			tpt.Append([]string{i18n.T("Args:")})
			for _, arg := range ptypeState.Args {
				tpt.Append([]string{"", fmt.Sprintf("- %v", arg)})
			}
		}
		if len(ptypeState.Limits) != 0 {
			tpt.Append([]string{i18n.T("Limits:")})
			for r, q := range ptypeState.Limits {
				tpt.Append([]string{"", fmt.Sprintf("%s %s", r, q)})
			}
		}
		if len(ptypeState.VolumeMounts) != 0 {
			tpt.Append([]string{i18n.T("Mounts:")})
			for _, mount := range ptypeState.VolumeMounts {
				tpt.Append([]string{"", fmt.Sprintf(i18n.T("%s from %s"), mount.MountPath, mount.Name)})
			}
		}
		sp := getContainerProbeString("", "", &ptypeState.StartupProbe)
		if sp != "" {
			tpt.Append([]string{i18n.T("Startup:"), strings.TrimSpace(sp)})
		}
		lp := getContainerProbeString("", "", &ptypeState.LivenessProbe)
		if lp != "" {
			tpt.Append([]string{i18n.T("Liveness:"), strings.TrimSpace(lp)})
		}
		rp := getContainerProbeString("", "", &ptypeState.ReadinessProbe)
		if rp != "" {
			tpt.Append([]string{i18n.T("Readiness:"), strings.TrimSpace(rp)})
		}
		if len(ptypeState.NodeSelector) != 0 {
			tpt.Append([]string{i18n.T("Node-Selectors:")})
			for k, v := range ptypeState.NodeSelector {
				tpt.Append([]string{"", fmt.Sprintf("%s=%s", k, v)})
			}
		}

	}
	tpt.Render()

	if len(events) != 0 {
		// table event
		te := d.getDefaultFormatTable([]string{})
		te.Append([]string{i18n.T("Events:")})
		te.Append([]string{d.indentString(i18n.T("REASON"), 2), i18n.T("MESSAGE"), i18n.T("CREATED")})
		for _, ev := range events {
			te.Append([]string{
				d.indentString(ev.Reason, 2),
				ev.Message,
				d.formatTime(ev.Created),
			})
		}
		te.Render()
	}
}

func parsePtsTargets(targets []string) (map[string]int, error) {
	targetMap := make(map[string]int)
	regex := regexp.MustCompile(`^([a-z0-9]+(?:-[a-z0-9]+)*)=([0-9]+)$`)
	var err error

	for _, target := range targets {
		if regex.MatchString(target) {
			captures := regex.FindStringSubmatch(target)
			targetMap[captures[1]], err = strconv.Atoi(captures[2])
			if err != nil {
				return nil, err
			}
		} else {
			return nil, fmt.Errorf(i18n.T("'%s' does not match the pattern 'ptype=num', ex: web=2"), target)
		}
	}

	return targetMap, nil
}
