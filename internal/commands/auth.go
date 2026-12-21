package commands

import (
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"

	drycc "github.com/drycc/controller-sdk-go"
	"github.com/drycc/controller-sdk-go/auth"
	"github.com/drycc/workflow-cli/pkg/i18n"
	"github.com/drycc/workflow-cli/pkg/settings"
)

// Login to a Drycc controller.
func (d *DryccCmd) Login(controller string, sslVerify bool, caCert string) error {
	normalized, upgraded := settings.NormalizeControllerURL(controller)
	if upgraded {
		d.PrintErrf(i18n.T("!    WARNING: controller URL %s uses http, which is no longer supported; using %s")+"\n", controller, normalized)
	}

	c, err := drycc.New(sslVerify, normalized, "")
	if err != nil {
		return err
	}
	if caCert != "" {
		if err := c.SetCACertFile(caCert); err != nil {
			return err
		}
	}

	// Set user agent for temporary client.
	c.UserAgent = settings.UserAgent

	if err = c.CheckConnection(); d.checkAPICompatibility(c, err) != nil {
		return tlsHintError(err)
	}

	token, err := d.TokensAdd(c, "workflow-cli", "yes", false)
	if err != nil {
		return err
	}
	// save settings
	s := settings.Settings{Client: c, CACert: caCert}
	s.Client.Token = token.Token
	s.Username = token.Username
	filename, err := s.Save(d.ConfigFile)
	if err != nil {
		return err
	}
	d.Printf(i18n.T("Logged in as %s\n"), token.Username)
	d.Printf(i18n.T("Configuration file written to %s\n"), filename)
	return nil
}

// tlsHintError adds actionable guidance to certificate verification failures.
func tlsHintError(err error) error {
	if err == nil {
		return nil
	}
	var certVerifyErr *tls.CertificateVerificationError
	var unknownAuthorityErr x509.UnknownAuthorityError
	if errors.As(err, &certVerifyErr) || errors.As(err, &unknownAuthorityErr) {
		return fmt.Errorf("%w\n%s", err, i18n.T("The controller certificate could not be verified. If the platform uses the default self-signed certificate, pass the platform CA with --ca-cert or retry with --ssl-verify=false."))
	}
	return err
}

// Logout from a Drycc controller.
func (d *DryccCmd) Logout() error {
	if err := settings.Delete(d.ConfigFile); err != nil {
		return err
	}

	d.Println(i18n.T("Logged out"))
	return nil
}

// Whoami prints the logged in user. If all is true, it fetches info from the controller to know
// more about the user.
func (d *DryccCmd) Whoami(all bool) error {
	s, err := settings.Load(d.ConfigFile)
	if err != nil {
		return err
	}

	if all {
		user, err := auth.Whoami(s.Client)
		if err != nil {
			return err
		}
		d.Println(user)
	} else {
		if s.Workspace != "" {
			d.Printf(i18n.T("You are %s at %s, workspace %s\n"), s.Username, s.Client.ControllerURL.String(), s.Workspace)
		} else {
			d.Printf(i18n.T("You are %s at %s\n"), s.Username, s.Client.ControllerURL.String())
		}
	}
	return nil
}
