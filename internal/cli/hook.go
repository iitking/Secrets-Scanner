/*
©AngelaMos | 2026
hook.go

"install-hook" and "uninstall-hook" subcommands for Git pre-commit hook management

"portia install-hook [repo-path]" installs a Git pre-commit hook under
.git/hooks/pre-commit that runs "portia git --staged --format terminal" before
every commit, blocking the commit if secrets are found. If a pre-commit hook
already exists and was not installed by portia, the portia check is appended to
the existing file rather than overwriting it. The hook file is made executable
after writing.

"portia uninstall-hook [repo-path]" reverses the installation: if the hook file
consists entirely of portia content it is deleted; if portia was appended to an
existing hook only the portia lines are stripped out.

Both commands walk up from the given path (defaulting to ".") to locate the
nearest .git/hooks/ directory, mirroring the behaviour of Git itself.

Connects to:
  cli/root.go  - registered as installHookCmd and uninstallHookCmd via rootCmd.AddCommand
  ui/color.go  - uses Green, Red, Cyan for coloured output
  ui/symbol.go - uses Check, Cross, Warning constants
*/

package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/CarterPerez-dev/portia/internal/ui"
)

// portiaHookMarker is the sentinel line written into every hook portia installs.
// Its presence is used to identify and safely remove portia-managed content.
const portiaHookMarker = "# Installed by portia — do not edit this line"

// portiaHookScript is the complete script written when portia owns the hook file.
const portiaHookScript = "#!/usr/bin/env sh\n" +
	portiaHookMarker + "\n" +
	"set -e\n" +
	"portia git --staged --format terminal\n"

// portiaHookAppend is the block appended when a foreign hook already exists.
const portiaHookAppend = "\n" +
	portiaHookMarker + "\n" +
	"portia git --staged --format terminal\n"

// ---------------------------------------------------------------------------
// install-hook
// ---------------------------------------------------------------------------

var installHookCmd = &cobra.Command{
	Use:   "install-hook [repo-path]",
	Short: "Install a Git pre-commit hook that runs portia before every commit",
	Long: `Install a Git pre-commit hook under .git/hooks/pre-commit.

The hook runs "portia git --staged --format terminal" before every commit and
blocks the commit if any secrets are detected. If a pre-commit hook already
exists and was not installed by portia, the portia check is appended rather
than overwriting the existing script.`,
	Args: cobra.MaximumNArgs(1),
	RunE: runInstallHook,
}

func runInstallHook(_ *cobra.Command, args []string) error {
	root := "."
	if len(args) > 0 {
		root = args[0]
	}

	hooksDir, err := findHooksDir(root)
	if err != nil {
		return err
	}

	hookPath := filepath.Join(hooksDir, "pre-commit")

	existing, readErr := os.ReadFile(hookPath) //nolint:gosec
	switch {
	case readErr == nil:
		// File exists — decide whether to overwrite or append.
		content := string(existing)
		if strings.Contains(content, portiaHookMarker) {
			// Already a portia hook (full or composite): overwrite with canonical script.
			if err := writeHook(hookPath, portiaHookScript); err != nil {
				return err
			}
		} else {
			// Foreign hook — append portia block and warn the user.
			fmt.Fprintf(os.Stderr, "%s %s\n",
				ui.Warning,
				ui.Yellow("existing pre-commit hook found — appending portia check"),
			)
			appended := content + portiaHookAppend
			if err := writeHook(hookPath, appended); err != nil {
				return err
			}
		}

	case os.IsNotExist(readErr):
		// No hook yet — write fresh.
		if err := writeHook(hookPath, portiaHookScript); err != nil {
			return err
		}

	default:
		return fmt.Errorf("read hook file: %w", readErr)
	}

	fmt.Fprintf(os.Stdout, "%s %s\n", //nolint:errcheck
		ui.Check,
		ui.Green("pre-commit hook installed → "+hookPath),
	)
	return nil
}

// ---------------------------------------------------------------------------
// uninstall-hook
// ---------------------------------------------------------------------------

var uninstallHookCmd = &cobra.Command{
	Use:   "uninstall-hook [repo-path]",
	Short: "Remove the portia pre-commit hook (or its lines from a composite hook)",
	Long: `Remove the portia-managed pre-commit hook.

If the hook file was installed entirely by portia the file is deleted. If portia
was appended to an existing hook only the portia lines are removed, leaving the
rest of the script intact.`,
	Args: cobra.MaximumNArgs(1),
	RunE: runUninstallHook,
}

func runUninstallHook(_ *cobra.Command, args []string) error {
	root := "."
	if len(args) > 0 {
		root = args[0]
	}

	hooksDir, err := findHooksDir(root)
	if err != nil {
		return err
	}

	hookPath := filepath.Join(hooksDir, "pre-commit")

	data, err := os.ReadFile(hookPath) //nolint:gosec
	if err != nil {
		if os.IsNotExist(err) {
			fmt.Fprintf(os.Stdout, "%s %s\n", //nolint:errcheck
				ui.Warning,
				ui.Cyan("no pre-commit hook found at "+hookPath),
			)
			return nil
		}
		return fmt.Errorf("read hook file: %w", err)
	}

	content := string(data)

	if !strings.Contains(content, portiaHookMarker) {
		fmt.Fprintf(os.Stdout, "%s %s\n", //nolint:errcheck
			ui.Warning,
			ui.Cyan("pre-commit hook at "+hookPath+" was not installed by portia — leaving it untouched"),
		)
		return nil
	}

	// Determine whether this is a pure portia hook or a composite hook.
	stripped := stripPortiaLines(content)
	stripped = strings.TrimRight(stripped, "\n")

	isPurePortia := stripped == "" ||
		stripped == "#!/usr/bin/env sh" ||
		stripped == "#!/bin/sh"

	if isPurePortia {
		if err := os.Remove(hookPath); err != nil {
			return fmt.Errorf("remove hook file: %w", err)
		}
		fmt.Fprintf(os.Stdout, "%s %s\n", //nolint:errcheck
			ui.Check,
			ui.Green("pre-commit hook removed → "+hookPath),
		)
		return nil
	}

	// Composite hook — write back without the portia block.
	cleaned := stripped + "\n"
	if err := writeHook(hookPath, cleaned); err != nil {
		return err
	}
	fmt.Fprintf(os.Stdout, "%s %s\n", //nolint:errcheck
		ui.Check,
		ui.Green("portia lines removed from "+hookPath),
	)
	return nil
}

// ---------------------------------------------------------------------------
// helpers
// ---------------------------------------------------------------------------

// findHooksDir walks up from start to locate the nearest .git/hooks directory.
func findHooksDir(start string) (string, error) {
	abs, err := filepath.Abs(start)
	if err != nil {
		return "", fmt.Errorf("resolve path: %w", err)
	}

	dir := abs
	for {
		candidate := filepath.Join(dir, ".git", "hooks")
		if info, err := os.Stat(candidate); err == nil && info.IsDir() {
			return candidate, nil
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}

	return "", fmt.Errorf("%s no .git/hooks directory found (started at %s)",
		ui.Cross, start)
}

// writeHook writes content to path and sets the executable bit.
func writeHook(path, content string) error {
	if err := os.WriteFile(path, []byte(content), 0o755); err != nil { //nolint:gosec
		return fmt.Errorf("write hook file: %w", err)
	}
	return nil
}

// stripPortiaLines removes the portia marker line and the command line that
// follows it, handling both the full-script and append variants.
func stripPortiaLines(content string) string {
	lines := strings.Split(content, "\n")
	out := make([]string, 0, len(lines))
	skip := false

	for _, line := range lines {
		if strings.TrimSpace(line) == portiaHookMarker {
			skip = true
			continue
		}
		if skip {
			// Remove the one command line that follows the marker.
			skip = false
			if strings.Contains(line, "portia git") {
				continue
			}
			// Not the portia command — keep it.
			out = append(out, line)
			continue
		}
		out = append(out, line)
	}

	return strings.Join(out, "\n")
}
