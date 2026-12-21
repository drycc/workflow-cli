package commands

import (
	"fmt"

	"github.com/drycc/controller-sdk-go/workspaces"
	"github.com/drycc/controller-sdk-go/workspaces/invitations"
	"github.com/drycc/controller-sdk-go/workspaces/members"
	"github.com/drycc/workflow-cli/pkg/i18n"
	"github.com/drycc/workflow-cli/pkg/settings"
)

// WorkspacesList lists workspaces visible to the current user.
func (d *DryccCmd) WorkspacesList(results int) error {
	s, err := settings.Load(d.ConfigFile)
	if err != nil {
		return err
	}

	if results == defaultLimit {
		results = s.Limit
	}

	wkspaces, count, err := workspaces.List(s.Client, results)
	if d.checkAPICompatibility(s.Client, err) != nil {
		return err
	}
	if count > 0 {
		table := d.getDefaultFormatTable([]string{i18n.T("NAME"), i18n.T("EMAIL"), i18n.T("CREATED"), i18n.T("UPDATED")})
		for _, ws := range wkspaces {
			table.Append([]string{
				ws.ID,
				ws.Email,
				d.formatTime(ws.Created),
				d.formatTime(ws.Updated),
			})
		}
		table.Render()
	} else {
		d.Println(i18n.T("No workspaces found."))
	}
	return nil
}

// WorkspacesCreate creates a new workspace.
func (d *DryccCmd) WorkspacesCreate(name, email string) error {
	s, err := settings.Load(d.ConfigFile)
	if err != nil {
		return err
	}

	d.Print(i18n.T("Creating Workspace... "))
	quit := progress(d.WOut)
	ws, err := workspaces.Create(s.Client, name, email)
	quit <- true
	<-quit
	if d.checkAPICompatibility(s.Client, err) != nil {
		return err
	}

	d.Printf(i18n.T("done, created %s\n"), ws.ID)
	return nil
}

// WorkspacesInfo shows detailed information about a workspace.
func (d *DryccCmd) WorkspacesInfo(name string, results int) error {
	s, err := settings.Load(d.ConfigFile)
	if err != nil {
		return err
	}

	ws, err := workspaces.Get(s.Client, name)
	if d.checkAPICompatibility(s.Client, err) != nil {
		return err
	}

	table := d.getDefaultFormatTable([]string{})
	table.Append([]string{i18n.T("Name:"), ws.ID})
	table.Append([]string{i18n.T("Email:"), ws.Email})
	table.Append([]string{i18n.T("Created:"), d.formatTime(ws.Created)})
	table.Append([]string{i18n.T("Updated:"), d.formatTime(ws.Updated)})

	if results == defaultLimit {
		results = s.Limit
	}

	// print members
	mems, _, err := members.List(s.Client, name, results)
	if d.checkAPICompatibility(s.Client, err) != nil {
		return err
	}
	if len(mems) > 0 {
		table.Append([]string{i18n.T("Members:")})
		for index, m := range mems {
			table.Append([]string{"", i18n.T("User:"), m.User})
			table.Append([]string{"", i18n.T("Email:"), m.Email})
			table.Append([]string{"", i18n.T("Role:"), m.Role})
			table.Append([]string{"", i18n.T("Alerts:"), fmt.Sprintf("%v", m.Alerts)})
			if len(mems) > index+1 {
				table.Append([]string{""})
			}
		}
	} else {
		table.Append([]string{i18n.T("Members:"), safeGetString("")})
	}

	table.Render()
	return nil
}

// WorkspacesDelete deletes a workspace.
func (d *DryccCmd) WorkspacesDelete(name, confirm string) error {
	s, err := settings.Load(d.ConfigFile)
	if err != nil {
		return err
	}

	if confirm == "" {
		d.Printf(i18n.T(` !    WARNING: Potentially Destructive Action
 !    This command will destroy the workspace: %s
 !    To proceed, type "%s" or re-run this command with --confirm=%s

> `), name, name, name)

		fmt.Scanln(&confirm)
	}

	if confirm != name {
		return fmt.Errorf(i18n.T("workspace %s does not match confirm %s, aborting"), name, confirm)
	}

	d.Printf(i18n.T("Destroying %s... "), name)
	quit := progress(d.WOut)
	err = workspaces.Delete(s.Client, name)
	quit <- true
	<-quit
	if d.checkAPICompatibility(s.Client, err) != nil {
		return err
	}

	d.Println(i18n.T("done"))
	return nil
}

// WorkspacesInvite invites a user to a workspace by email.
func (d *DryccCmd) WorkspacesInvite(workspace, email string) error {
	s, err := settings.Load(d.ConfigFile)
	if err != nil {
		return err
	}

	d.Printf(i18n.T("Inviting %s to %s... "), email, workspace)
	quit := progress(d.WOut)
	_, err = invitations.Create(s.Client, workspace, email)
	quit <- true
	<-quit
	if d.checkAPICompatibility(s.Client, err) != nil {
		return err
	}

	d.Println(i18n.T("done"))
	return nil
}

// WorkspacesRemove removes a user from a workspace.
func (d *DryccCmd) WorkspacesRemove(workspace, username string) error {
	s, err := settings.Load(d.ConfigFile)
	if err != nil {
		return err
	}

	d.Printf(i18n.T("Removing %s from %s... "), username, workspace)
	quit := progress(d.WOut)
	err = members.Delete(s.Client, workspace, username)
	quit <- true
	<-quit
	if d.checkAPICompatibility(s.Client, err) != nil {
		return err
	}

	d.Println(i18n.T("done"))
	return nil
}

// WorkspacesUpdate updates a workspace member's role and/or alerts setting.
func (d *DryccCmd) WorkspacesUpdate(workspace, username, role string, alerts *bool) error {
	s, err := settings.Load(d.ConfigFile)
	if err != nil {
		return err
	}

	d.Printf(i18n.T("Updating %s in %s... "), username, workspace)
	quit := progress(d.WOut)
	member, err := members.Update(s.Client, workspace, username, role, alerts)
	quit <- true
	<-quit
	if d.checkAPICompatibility(s.Client, err) != nil {
		return err
	}

	d.Printf(i18n.T("done, %s is now role=%s alerts=%v in %s\n"), member.User, member.Role, member.Alerts, workspace)
	return nil
}

// WorkspacesSwitch switches the default workspace in the client configuration.
func (d *DryccCmd) WorkspacesSwitch(name string) error {
	s, err := settings.Load(d.ConfigFile)
	if err != nil {
		return err
	}

	// Verify the workspace exists
	_, err = workspaces.Get(s.Client, name)
	if d.checkAPICompatibility(s.Client, err) != nil {
		return err
	}

	s.Workspace = name
	filename, err := s.Save(d.ConfigFile)
	if err != nil {
		return err
	}

	d.Printf(i18n.T("Switched to workspace %s\n"), name)
	d.Printf(i18n.T("Configuration file written to %s\n"), filename)
	return nil
}
