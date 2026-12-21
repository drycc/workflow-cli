package commands

import (
	"fmt"

	"github.com/drycc/controller-sdk-go/domains"
	"github.com/drycc/workflow-cli/internal/loader"
	"github.com/drycc/workflow-cli/pkg/i18n"
)

// DomainsList lists domains registered with an app.
func (d *DryccCmd) DomainsList(appID string, results int) error {
	appID, s, err := loader.LoadAppSettings(d.ConfigFile, appID)
	if err != nil {
		return err
	}

	if results == defaultLimit {
		results = s.Limit
	}

	domains, count, err := domains.List(s.Client, appID, results)
	if d.checkAPICompatibility(s.Client, err) != nil {
		return err
	}
	if count > 0 {
		table := d.getDefaultFormatTable([]string{i18n.T("APP"), i18n.T("PTYPE"), i18n.T("CREATED"), i18n.T("UPDATED"), i18n.T("DOMAIN")})
		for _, domain := range domains {
			table.Append([]string{
				domain.App,
				domain.Ptype,
				d.formatTime(domain.Created),
				d.formatTime(domain.Updated),
				domain.Domain,
			})
		}
		table.Render()
	} else {
		d.Println(fmt.Sprintf(i18n.T("No domains found in %s app."), appID))
	}
	return nil
}

// DomainsAdd adds a domain to an app.
func (d *DryccCmd) DomainsAdd(appID, domain, ptype string) error {
	appID, s, err := loader.LoadAppSettings(d.ConfigFile, appID)
	if err != nil {
		return err
	}

	d.Printf(i18n.T("Adding %s to %s... "), domain, appID)

	quit := progress(d.WOut)
	_, err = domains.New(s.Client, appID, domain, ptype)
	quit <- true
	<-quit
	if d.checkAPICompatibility(s.Client, err) != nil {
		return err
	}

	d.Println(i18n.T("done"))
	return nil
}

// DomainsRemove removes a domain registered with an app.
func (d *DryccCmd) DomainsRemove(appID, domain string) error {
	appID, s, err := loader.LoadAppSettings(d.ConfigFile, appID)
	if err != nil {
		return err
	}

	d.Printf(i18n.T("Removing %s from %s... "), domain, appID)

	quit := progress(d.WOut)
	err = domains.Delete(s.Client, appID, domain)
	quit <- true
	<-quit
	if d.checkAPICompatibility(s.Client, err) != nil {
		return err
	}

	d.Println(i18n.T("done"))
	return nil
}
