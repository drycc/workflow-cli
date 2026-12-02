package commands

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os/exec"
	"runtime"
	"time"

	drycc "github.com/drycc/controller-sdk-go"
	"github.com/drycc/controller-sdk-go/api"
	"github.com/drycc/controller-sdk-go/auth"
	"github.com/drycc/controller-sdk-go/tokens"
	"github.com/drycc/workflow-cli/pkg/settings"
)

// TokensList lists authentication tokens.
func (d *DryccCmd) TokensList(results int) error {
	s, err := settings.Load(d.ConfigFile)
	if err != nil {
		return err
	}

	if results == defaultLimit {
		results = s.Limit
	}

	tokens, _, err := tokens.List(s.Client, results)
	if d.checkAPICompatibility(s.Client, err) != nil {
		return err
	}
	table := d.getDefaultFormatTable([]string{"UUID", "OWNER", "ALIAS", "KEY", "CREATE", "UPDATED"})
	for _, token := range tokens {
		table.Append([]string{
			token.UUID,
			token.Owner,
			safeGetString(token.Alias),
			token.Key,
			d.formatTime(token.Created),
			d.formatTime(token.Updated),
		})
	}
	table.Render()
	return nil
}

// TokensAdd creates a new authentication token.
func (d *DryccCmd) TokensAdd(c *drycc.Client, alias, confirm string, render bool) (*api.AuthTokenResponse, error) {
	if c == nil {
		s, err := settings.Load(d.ConfigFile)
		if err != nil {
			return nil, err
		}
		c = s.Client
	}

	if confirm == "" {
		d.Printf(` !    WARNING: Make sure to copy your token now.
 !    You won't be able to see it again, please confirm whether to continue.
 !    To proceed, type "yes" !

> `)

		fmt.Scanln(&confirm)
	}

	if confirm != "yes" {
		return nil, fmt.Errorf("cancel the creation of %s's token, aborting", alias)
	}

	location, err := auth.Login(c)
	if err != nil && d.checkAPICompatibility(c, err) != nil {
		return nil, err
	}
	if location == "" {
		return nil, errors.New("browser login response missing Location")
	}
	u, err := url.Parse(location)
	if err != nil {
		return nil, fmt.Errorf("invalid browser login Location %q: %w", location, err)
	}
	key := u.Query().Get("key")
	if key == "" {
		return nil, errors.New("browser login Location missing key")
	}

	d.Printf("Opening browser to %s\n", location)
	d.Print("Waiting for login... ")
	if err = d.openBrower(location); err != nil {
		d.Print("Cannot open browser, please visit the website in yourself")
	}
	quit := progress(d.WOut)
	token, err := d.doToken(c, key, alias)
	quit <- true
	<-quit
	if err != nil {
		return nil, err
	}
	if render {
		table := d.getDefaultFormatTable([]string{"USERNAME", "TOKEN"})
		table.Append([]string{token.Username, token.Token})
		table.Render()
	}
	return token, nil
}

// TokensRemove deletes an authentication token.
func (d *DryccCmd) TokensRemove(id, confirm string) error {
	s, err := settings.Load(d.ConfigFile)
	if err != nil {
		return err
	}

	if confirm == "" {
		d.Printf(` !    WARNING: You cannot undo this action.
 !    Any using this token will no longer be able to access the Controller API.
 !    To proceed, type "yes" !

> `)

		fmt.Scanln(&confirm)
	}

	if confirm != "yes" {
		d.Println("skip")
		return nil
	}

	err = tokens.Delete(s.Client, id)
	if err != nil {
		return err
	}
	d.Println("done")
	return nil
}

func (d *DryccCmd) openBrower(URL string) error {
	if d.browserOpener != nil {
		return d.browserOpener(URL)
	}

	commands := map[string]string{
		"windows": "start",
		"darwin":  "open",
		"linux":   "xdg-open",
	}
	run, ok := commands[runtime.GOOS]
	if !ok {
		return errors.New("warning: Cannot open browser")
	}
	cmd := exec.Command(run, URL)
	err := cmd.Start()
	if err != nil {
		return errors.New("warning: Cannot open browser")
	}

	return nil
}

const (
	defaultTokenPollInterval = 5 * time.Second
	defaultTokenPollTimeout  = 10 * time.Minute
)

func (d *DryccCmd) doToken(c *drycc.Client, key, alias string) (*api.AuthTokenResponse, error) {
	deadline := time.Now().Add(d.tokenTimeout())
	timeoutErr := errors.New("browser login timed out waiting for authorization")
	for {
		remaining := time.Until(deadline)
		if remaining <= 0 {
			return nil, timeoutErr
		}
		token, err := requestTokenWithTimeout(c, key, alias, remaining)
		if errors.Is(err, context.DeadlineExceeded) {
			return nil, timeoutErr
		}
		if err == nil || drycc.IsErrAPIMismatch(err) {
			if err != nil {
				d.checkAPICompatibility(c, err)
			}
			if token.Token == "" || token.Token == "fail" {
				return nil, errors.New("browser login returned an invalid token")
			}
			return &token, nil
		}

		var notFound drycc.ErrNotFound
		if !errors.As(err, &notFound) {
			return nil, fmt.Errorf("browser login failed: %w", err)
		}
		remaining = time.Until(deadline)
		if remaining <= 0 {
			return nil, timeoutErr
		}
		sleep := d.tokenInterval()
		if sleep > remaining {
			sleep = remaining
		}
		time.Sleep(sleep)
		if !time.Now().Before(deadline) {
			return nil, timeoutErr
		}
	}
}

func requestTokenWithTimeout(c *drycc.Client, key, alias string, remaining time.Duration) (api.AuthTokenResponse, error) {
	previousTimeout := c.HTTPClient.Timeout
	if previousTimeout <= 0 || remaining < previousTimeout {
		c.HTTPClient.Timeout = remaining
	}
	defer func() {
		c.HTTPClient.Timeout = previousTimeout
	}()
	return auth.Token(c, key, alias)
}

func (d *DryccCmd) tokenInterval() time.Duration {
	if d.tokenPollInterval > 0 {
		return d.tokenPollInterval
	}
	return defaultTokenPollInterval
}

func (d *DryccCmd) tokenTimeout() time.Duration {
	if d.tokenPollTimeout > 0 {
		return d.tokenPollTimeout
	}
	return defaultTokenPollTimeout
}
