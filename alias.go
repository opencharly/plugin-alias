package alias

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

const aliasMarker = "# charly-alias"

// AliasInfo is the metadata a wrapper script carries.
type AliasInfo struct {
	Name       string `json:"name"`
	Deployment string `json:"deployment"`
	Command    string `json:"command"`
}

// generateAliasScript is the wrapper for one host alias (D-CANDY-12): it runs the alias's command through
// `charly cmd <deployment>` (D-CLI-3), forwarding every argument as typed. The name and command are #Name
// words (D-CANDY-12, #Alias), and the deployment is a node identity, so none needs shell quoting.
func generateAliasScript(deployment, command string) string {
	return fmt.Sprintf(`#!/bin/sh
%s
# deployment: %s
# command: %s
exec charly cmd %s %s "$@"
`, aliasMarker, deployment, command, deployment, command)
}

// freeAliasPath refuses a name at which anything stands that is no wrapper of this deployment: the directory is the
// user's own, and what is there belongs to them or to another deployment.
func freeAliasPath(dir, name, deployment string) error {
	path := filepath.Join(dir, name)
	if _, err := os.Lstat(path); errors.Is(err, fs.ErrNotExist) {
		return nil
	} else if err != nil {
		return err
	}
	found, err := parseAliasScript(path)
	switch {
	case err != nil:
		return err
	case found == nil:
		return fmt.Errorf("%s exists and is no charly alias: it stays as it is", path)
	case found.Deployment != deployment:
		return fmt.Errorf("%s is an alias of deployment %s: it stays as it is until that alias is removed", path, found.Deployment)
	}
	return nil
}

// writeAliasScript writes a wrapper script to dir/name with mode 0755, over nothing but a wrapper of the same
// deployment.
func writeAliasScript(dir, name, deployment, command string) error {
	if err := freeAliasPath(dir, name, deployment); err != nil {
		return err
	}
	path := filepath.Join(dir, name)
	content := generateAliasScript(deployment, command)
	if err := os.WriteFile(path, []byte(content), 0755); err != nil {
		return fmt.Errorf("writing alias script %s: %w", path, err)
	}
	return nil
}

// removeAliasScript verifies the file has the charly-alias marker, then deletes it.
func removeAliasScript(dir, name string) error {
	path := filepath.Join(dir, name)

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("alias %q not found in %s", name, dir)
		}
		return err
	}

	if !strings.Contains(string(data), aliasMarker) {
		return fmt.Errorf("%s is not a charly alias (missing marker)", path)
	}

	return os.Remove(path)
}

// listAliasScripts scans dir for files with the charly-alias marker and returns their metadata.
func listAliasScripts(dir string) ([]AliasInfo, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}

	var aliases []AliasInfo
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		path := filepath.Join(dir, entry.Name())
		info, err := parseAliasScript(path)
		if err != nil {
			return nil, err
		}
		if info == nil {
			continue
		}
		info.Name = entry.Name()
		aliases = append(aliases, *info)
	}

	return aliases, nil
}

// wrapperLimit is more than any wrapper generateAliasScript writes, whose three names are #Name words and a node
// identity. No more of a file is read: the directory is the user's own, and holds programs of any size.
const wrapperLimit = 4096

// parseAliasScript reads a file and extracts alias metadata if it has the marker. What is no file, a link that leads
// nowhere included, is no wrapper.
func parseAliasScript(path string) (*AliasInfo, error) {
	of, err := os.Stat(path)
	if errors.Is(err, fs.ErrNotExist) || (err == nil && !of.Mode().IsRegular()) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	head, err := io.ReadAll(io.LimitReader(file, wrapperLimit))
	if err := errors.Join(err, file.Close()); err != nil {
		return nil, err
	}

	scanner := bufio.NewScanner(bytes.NewReader(head))
	var hasMarker bool
	var deployment, command string

	for scanner.Scan() {
		line := scanner.Text()
		if line == aliasMarker {
			hasMarker = true
		}
		if after, ok := strings.CutPrefix(line, "# deployment: "); ok {
			deployment = after
		}
		if after, ok := strings.CutPrefix(line, "# command: "); ok {
			command = after
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("parsing alias script %s: %w", path, err)
	}

	if !hasMarker {
		return nil, nil
	}

	return &AliasInfo{Deployment: deployment, Command: command}, nil
}
