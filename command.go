package alias

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"

	"github.com/opencharly/sdk"
	"github.com/opencharly/spec/spec"
)

// command.go — the `charly alias` command rows (D-CLI-8). Core reads the command line by the plugin's
// #AliasSubcommand definition (schema/alias.cue) and hands the parsed arguments by name under
// #RunInput.config; each row reads its own struct.

type aliasArgs struct {
	Add       *aliasAdd       `json:"add"`
	Install   *aliasInstall   `json:"install"`
	List      *aliasList      `json:"list"`
	Remove    *aliasRemove    `json:"remove"`
	Uninstall *aliasUninstall `json:"uninstall"`
}

type aliasAdd struct {
	Name       string `json:"name"`
	Deployment string `json:"deployment"`
	Command    string `json:"command"`
	Dest       string `json:"dest"`
}

type aliasInstall struct {
	Deployment string `json:"deployment"`
	Dest       string `json:"dest"`
}

type aliasList struct {
	Dest string `json:"dest"`
}

type aliasRemove struct {
	Name string `json:"name"`
	Dest string `json:"dest"`
}

type aliasUninstall struct {
	Deployment string `json:"deployment"`
	Dest       string `json:"dest"`
}

// runAlias is the `run` row of `subcommand:alias`: it dispatches the one row core selected from the parsed
// arguments.
func runAlias(ctx context.Context, c sdk.Command, a aliasArgs) error {
	// sdk.ServeCommandTable accepts only a config naming exactly one row, so exactly one of the five
	// arguments is set here.
	exec, err := hostExecutor(ctx)
	if err != nil {
		return err
	}
	dest := ""
	switch {
	case a.List != nil:
		dest = a.List.Dest
	case a.Remove != nil:
		dest = a.Remove.Dest
	case a.Uninstall != nil:
		dest = a.Uninstall.Dest
	case a.Add != nil:
		dest = a.Add.Dest
	case a.Install != nil:
		dest = a.Install.Dest
	}
	dir, err := resolveDest(ctx, exec, dest)
	if err != nil {
		return err
	}
	switch {
	case a.List != nil:
		return listAliases(c, dir)
	case a.Remove != nil:
		return removeAlias(c, dir, a.Remove.Name)
	case a.Uninstall != nil:
		return uninstallAliases(c, dir, a.Uninstall.Deployment)
	case a.Add != nil:
		return addAlias(ctx, c, exec, dir, a.Add)
	default:
		return installAliases(ctx, c, exec, dir, a.Install.Deployment)
	}
}

// resolveDest resolves a host path through core's `host_path` store (D-PROTO-24, D-STORE-13): a plugin starts
// without an environment, so the place a `~` or root-token path names on charly's host is core's to say. It
// holds no default of its own: the schema's default fills dest in through core (D-LAW-5).
func resolveDest(ctx context.Context, exec *sdk.Executor, dest string) (string, error) {
	if dest == "" {
		return "", fmt.Errorf("alias: dest is empty; the schema's default is ~/.local/bin")
	}
	val, err := exec.Get(ctx, spec.StoreKeyWire{HostPath: spec.HostPath(dest)})
	if err != nil {
		return "", fmt.Errorf("resolve dest %q: %w", dest, err)
	}
	if val.HostPath == "" {
		return "", fmt.Errorf("resolve dest %q: the host_path store answered no directory", dest)
	}
	return string(val.HostPath), nil
}

func listAliases(c sdk.Command, dest string) error {
	aliases, err := listAliasScripts(dest)
	if err != nil {
		return err
	}
	if aliases == nil {
		aliases = []AliasInfo{}
	}
	if c.Format == "json" {
		return writeJSON(c, aliases)
	}
	for _, a := range aliases {
		if _, err := fmt.Fprintf(c.Stdout, "%s\t%s\t%s\n", a.Name, a.Deployment, a.Command); err != nil {
			return err
		}
	}
	return nil
}

func removeAlias(c sdk.Command, dest, name string) error {
	if err := removeAliasScript(dest, name); err != nil {
		return err
	}
	if c.Format == "json" {
		return writeJSON(c, map[string]any{"name": name, "removed": true})
	}
	_, err := fmt.Fprintf(c.Stderr, "Removed alias %s\n", name)
	return err
}

func uninstallAliases(c sdk.Command, dest, deployment string) error {
	aliases, err := listAliasScripts(dest)
	if err != nil {
		return err
	}
	removed := []string{}
	var unsaid error // what could not be printed, which leaves no alias behind
	for _, a := range aliases {
		if a.Deployment != deployment {
			continue
		}
		if err := os.Remove(dest + "/" + a.Name); err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("removing %s: %w", a.Name, err)
		}
		removed = append(removed, a.Name)
		if c.Format != "json" {
			_, err := fmt.Fprintf(c.Stderr, "Removed %s\n", a.Name)
			unsaid = errors.Join(unsaid, err)
		}
	}
	if c.Format == "json" {
		return writeJSON(c, map[string]any{"deployment": deployment, "removed": removed})
	}
	_, err = fmt.Fprintf(c.Stderr, "Removed %d alias(es) for %s\n", len(removed), deployment)
	return errors.Join(unsaid, err)
}

func addAlias(ctx context.Context, c sdk.Command, exec *sdk.Executor, dest string, a *aliasAdd) error {
	doc, err := readLocalDocument(ctx, exec)
	if err != nil {
		return err
	}
	if _, _, err := findDeployment(doc, a.Deployment); err != nil {
		return err
	}
	command := a.Command
	if err := os.MkdirAll(dest, 0755); err != nil {
		return fmt.Errorf("creating directory %s: %w", dest, err)
	}
	if err := writeAliasScript(dest, a.Name, a.Deployment, command); err != nil {
		return err
	}
	info := AliasInfo{Name: a.Name, Deployment: a.Deployment, Command: command}
	if c.Format == "json" {
		return writeJSON(c, info)
	}
	_, err = fmt.Fprintf(c.Stderr, "Created alias %s -> %s (deployment: %s)\n", a.Name, command, a.Deployment)
	return err
}

func installAliases(ctx context.Context, c sdk.Command, exec *sdk.Executor, dest, deployment string) error {
	aliases, err := deploymentAliases(ctx, exec, deployment)
	if err != nil {
		return err
	}
	installed := []AliasInfo{}
	if len(aliases) == 0 {
		if c.Format == "json" {
			return writeJSON(c, map[string]any{"deployment": deployment, "installed": installed})
		}
		_, err := fmt.Fprintf(c.Stderr, "No aliases defined for deployment %s\n", deployment)
		return err
	}
	if err := os.MkdirAll(dest, 0755); err != nil {
		return fmt.Errorf("creating directory %s: %w", dest, err)
	}
	for _, a := range aliases { // all names first: a refusal installs none
		if err := freeAliasPath(dest, a.Name, deployment); err != nil {
			return err
		}
	}
	var unsaid error // what could not be printed, which leaves no alias out
	for _, a := range aliases {
		if err := writeAliasScript(dest, a.Name, deployment, a.Command); err != nil {
			return err
		}
		installed = append(installed, AliasInfo{Name: a.Name, Deployment: deployment, Command: a.Command})
		if c.Format != "json" {
			_, err := fmt.Fprintf(c.Stderr, "Installed %s -> %s\n", a.Name, a.Command)
			unsaid = errors.Join(unsaid, err)
		}
	}
	if c.Format == "json" {
		return writeJSON(c, map[string]any{"deployment": deployment, "installed": installed})
	}
	_, err = fmt.Fprintf(c.Stderr, "Installed %d alias(es) for %s\n", len(installed), deployment)
	return errors.Join(unsaid, err)
}

// writeJSON writes v as one JSON document to the command's stdout (D-CLI-4).
func writeJSON(c sdk.Command, v any) error {
	enc := json.NewEncoder(c.Stdout)
	return enc.Encode(v)
}

// runAliasCLI is the direct-invocation mode (the plugin binary run with no host service). Core runs the
// command through the `run` row on the method table; the direct mode parses nothing and says so.
func runAliasCLI(_ context.Context, _ []string) error {
	return fmt.Errorf("charly alias runs through charly: the plugin serves the method table and has no direct CLI of its own")
}
