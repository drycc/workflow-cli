package commands

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	drycc "github.com/drycc/controller-sdk-go"
	"github.com/drycc/controller-sdk-go/builds"
	"github.com/drycc/workflow-cli/internal/loader"
	"github.com/drycc/workflow-cli/pkg/coder"
	"github.com/drycc/workflow-cli/pkg/i18n"
	yaml "gopkg.in/yaml.v3"
)

// BuildsInfo lists an app's builds.
func (d *DryccCmd) BuildsInfo(appID string, version int) error {
	appID, s, err := loader.LoadAppSettings(d.ConfigFile, appID)
	if err != nil {
		return err
	}

	build, err := builds.Get(s.Client, appID, version)
	if d.checkAPICompatibility(s.Client, err) != nil {
		return err
	}
	table := d.getDefaultFormatTable([]string{})
	table.Append([]string{i18n.T("App:"), build.App})
	table.Append([]string{i18n.T("Sha:"), build.Sha})
	table.Append([]string{i18n.T("UUID:"), build.UUID})
	table.Append([]string{i18n.T("Image:"), build.Image})
	table.Append([]string{i18n.T("Stack:"), build.Stack})
	table.Append([]string{i18n.T("Created:"), build.Created})
	table.Append([]string{i18n.T("Updated:"), build.Updated})
	table.Render()

	return nil
}

// BuildsCreate creates a build for an app.
func (d *DryccCmd) BuildsCreate(appID, image, stack, procfile, dryccpath, confirm string) error {
	appID, s, err := loader.LoadAppSettings(d.ConfigFile, appID)
	if err != nil {
		return err
	}

	procfileMap := make(map[string]string)
	if _, err := os.Stat(procfile); err == nil {
		contents, err := os.ReadFile(procfile)
		if err != nil {
			return err
		}

		if procfileMap, err = parseProcfile(contents); err != nil {
			return err
		}
	}

	dryccfileMap := make(map[string]any)
	if info, err := os.Stat(dryccpath); err == nil && info.IsDir() {
		if dryccfileMap, err = drycc.ParseDryccfile(dryccpath); err != nil {
			return err
		}
	}

	if len(procfileMap) > 0 && len(dryccfileMap) > 0 {
		d.Println(i18n.T("Warning: Both .drycc/ and Procfile found. .drycc/ takes priority and Procfile will be ignored. Consider removing Procfile if it's no longer needed."))
	}

	// check procfileMap dryccfileMap stack is exist
	err = buildConfirmAction(s.Client, appID, procfileMap, dryccfileMap, confirm)
	if err != nil {
		return err
	}
	d.Print(i18n.T("Creating build... "))
	quit := progress(d.WOut)
	_, err = builds.New(s.Client, appID, image, stack, procfileMap, dryccfileMap)
	quit <- true
	<-quit
	if d.checkAPICompatibility(s.Client, err) != nil {
		return err
	}

	d.Println(i18n.T("done"))

	return nil
}

// BuildsFetch fetches a build for an app and saves the Procfile and Dryccfile to local files.
func (d *DryccCmd) BuildsFetch(appID string, version int, procfile, dryccpath, confirm string, save bool) error {
	appID, s, err := loader.LoadAppSettings(d.ConfigFile, appID)
	if err != nil {
		return err
	}

	build, err := builds.Get(s.Client, appID, version)
	if d.checkAPICompatibility(s.Client, err) != nil {
		return err
	}
	// Confirm again
	err = buildFetchConfirmAction(confirm, procfile, dryccpath, save)
	if err != nil {
		return err
	}

	if len(build.Procfile) != 0 {
		err := writeProcfileToPath(d, procfile, build.Procfile, save)
		if err != nil {
			return fmt.Errorf(i18n.T("failed to write Procfile: %w"), err)
		}
	}

	if len(build.Dryccfile) != 0 {
		err := writeDryccfileToPath(d, dryccpath, build.Dryccfile, save)
		if err != nil {
			return fmt.Errorf(i18n.T("failed to write Dryccfile: %w"), err)
		}
	}
	if save {
		d.Println(i18n.T("done"))
	}
	return nil
}

func writeProcfileToPath(d *DryccCmd, procfile string, Procinfo map[string]string, save bool) error {
	if save {
		os.Remove(procfile)
		err := os.WriteFile(procfile, []byte(d.toYamlString(Procinfo, 2)), 0o664)
		return err
	}
	d.Println(i18n.T("---\n# Source:"), procfile)
	d.Println(d.toYamlString(Procinfo, 2))
	return nil
}

func writeDryccfileToPath(d *DryccCmd, dryccpath string, dryccfile map[string]any, save bool) error {
	// Create the directory if it doesn't exist
	if save {
		os.Remove(dryccpath)
		os.ReadDir(dryccpath)
		err := os.MkdirAll(dryccpath, os.ModePerm)
		if err != nil {
			return fmt.Errorf(i18n.T("failed to create directory: %w"), err)
		}
	}

	// Write config section
	if config, ok := dryccfile["config"].(map[string]any); ok {
		configDir := filepath.Join(dryccpath, "config")
		if save {
			err := os.MkdirAll(configDir, os.ModePerm)
			if err != nil {
				return fmt.Errorf(i18n.T("failed to create config directory: %w"), err)
			}
		}

		for key, values := range config {
			envFilePath := filepath.Join(configDir, key)
			var content string
			for k, v := range values.(map[string]any) {
				// Append each key-value pair with newline
				content += fmt.Sprintf("%s=%v\n", k, v)
			}
			// Write accumulated content once
			if save {
				err := os.WriteFile(envFilePath, []byte(content), 0o664)
				if err != nil {
					return fmt.Errorf(i18n.T("failed to write env file: %w"), err)
				}
			} else {
				d.Println(i18n.T("---\n# Source:"), envFilePath)
				d.Println(content)
			}
		}
	}

	// Write pipeline section
	if pipeline, ok := dryccfile["pipeline"].(map[string]any); ok {
		for fileName, pipelineConfig := range pipeline {
			filePath := filepath.Join(dryccpath, fileName)
			tomlContent, err := coder.MarshalTOML(pipelineConfig)
			if err != nil {
				return fmt.Errorf(i18n.T("failed to marshal pipeline config: %w"), err)
			}
			if save {
				err := os.WriteFile(filePath, tomlContent, 0o664)
				if err != nil {
					return fmt.Errorf(i18n.T("failed to write pipeline file: %w"), err)
				}
			} else {
				d.Println(i18n.T("---\n# Source:"), filePath)
				d.Println(string(tomlContent))
			}
		}
	}

	return nil
}

func parseProcfile(procfile []byte) (map[string]string, error) {
	procfileMap := make(map[string]string)
	return procfileMap, yaml.Unmarshal(procfile, &procfileMap)
}

func buildConfirmAction(c *drycc.Client, appID string, procfileMap map[string]string,
	dryccfileMap map[string]any, confirm string,
) error {
	build, _ := builds.Get(c, appID, 0)

	if ((len(build.Procfile) != 0 && len(procfileMap) == 0) || (len(build.Dryccfile) != 0 && len(dryccfileMap) == 0)) && (confirm == "" || confirm != "yes") {
		// hint
		fmt.Print(i18n.T(` !    WARNING: Potentially Build Create Action
 !    The Procfile or drycc file is empty, not last time
 !    To proceed, type "yes" !

> `))

		fmt.Scanln(&confirm)
		if confirm != "yes" {
			return errors.New(i18n.T("cancel the build create action"))
		}
	}
	return nil
}

func buildFetchConfirmAction(confirm, procfile, dryccpath string, save bool) error {
	if save && (confirm == "" || confirm != "yes") {
		// hint
		highlight := func(value string) string { return "\x1b[1m" + value + "\x1b[0m" }
		msg := fmt.Sprintf(i18n.T(" !    WARNING: Potentially Build Fetch Action\n !    This operation will overwrite the current %s or %s locally\n !    To proceed, type \"yes\" !\n\n> "), highlight(procfile), highlight(dryccpath))

		fmt.Print(msg)
		fmt.Scanln(&confirm)
		if confirm != "yes" {
			return errors.New(i18n.T("cancel the build fetch action"))
		}
	}
	return nil
}
