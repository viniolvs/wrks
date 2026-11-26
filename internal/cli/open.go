package cli

import (
	"context"
	"fmt"
	"os/exec"
	"runtime"
)

// SystemLinkOpener delegates URL opening to the platform's registered browser.
type SystemLinkOpener struct{}

// Open starts the operating system's URL handler without waiting for the browser.
func (SystemLinkOpener) Open(ctx context.Context, target string) error {
	var name string
	var args []string
	switch runtime.GOOS {
	case "darwin":
		name, args = "open", []string{target}
	case "windows":
		name, args = "rundll32", []string{"url.dll,FileProtocolHandler", target}
	default:
		name, args = "xdg-open", []string{target}
	}
	path, err := exec.LookPath(name)
	if err != nil {
		return fmt.Errorf("find browser opener: %w", err)
	}
	process := exec.CommandContext(ctx, path, args...)
	if err := process.Start(); err != nil {
		return fmt.Errorf("start browser opener: %w", err)
	}
	if err := process.Process.Release(); err != nil {
		return fmt.Errorf("release browser opener: %w", err)
	}
	return nil
}
