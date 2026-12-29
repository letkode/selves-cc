package cli

import (
	"context"
	"os"
	"path/filepath"
	"runtime"

	"github.com/spf13/cobra"
	kit "go.letkode.cl/cli-kit/update"
	"go.letkode.cl/selves/internal/buildinfo"
	"go.letkode.cl/selves/internal/msg"
	"go.letkode.cl/selves/internal/ui"
	"go.letkode.cl/selves/internal/update"
)

// checksums is the signed list of a release.
const checksums = "SHA256SUMS"

// assetName is the release file of this system.
func assetName(goos, goarch string) string {
	name := buildinfo.Name + "_" + goos + "_" + goarch
	if goos == "windows" {
		name += ".exe"
	}
	return name
}

// releaseClient reads the releases and verifies them with the built-in key.
func (a *app) releaseClient() (kit.Client, error) {
	if a.releases != nil {
		return a.releases()
	}
	key, err := update.PublicKey()
	if err != nil {
		return kit.Client{}, err
	}
	// Tags carry no prefix.
	return kit.Client{Repo: buildinfo.Repo, PublicKey: key, ChecksumsFile: checksums,
		Token: a.getenv(buildinfo.EnvPrefix() + "GITHUB_TOKEN")}, nil
}

func updateError(err error) error {
	return &ui.UserError{
		Msg:  msgf("update.failed", kit.Message(err, msg.Lang())),
		Hint: msgf("update.hint", buildinfo.Repo),
		Code: ui.ExitError,
	}
}

func newUpdateCmd(a *app) *cobra.Command {
	var check, force bool
	cmd := &cobra.Command{
		Use: "update [--check] [--force]", Short: msg.T("update.short"), Args: noArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := cmd.Context()
			if ctx == nil {
				ctx = context.Background()
			}
			return a.update(ctx, check, force)
		},
	}
	cmd.Flags().BoolVar(&check, "check", false, msg.T("update.check"))
	cmd.Flags().BoolVar(&force, "force", false, msg.T("update.force"))
	return cmd
}

func (a *app) update(ctx context.Context, check, force bool) error {
	client, err := a.releaseClient()
	if err != nil {
		return updateError(err)
	}
	release, err := client.Latest(ctx)
	if err != nil {
		return updateError(err)
	}
	current := buildinfo.Version
	if !force {
		if !kit.IsRelease(current) {
			return failure("update.development", current, release.Version)
		}
		if !kit.Newer(release.Version, current) {
			a.out.OK(msg.T("update.latest"), current)
			return nil
		}
	}
	if check {
		a.out.Info(msg.T("update.available"), release.Version, current, buildinfo.Name)
		return nil
	}
	self, err := a.self()
	if err != nil {
		return updateError(err)
	}
	// Downloaded and verified before anything is replaced.
	staged := self + ".new"
	defer func() { _ = os.Remove(staged) }() // no-op once renamed
	if err := client.Fetch(ctx, release, assetName(runtime.GOOS, runtime.GOARCH), staged); err != nil {
		return updateError(err)
	}
	if err := kit.Replace(self, staged); err != nil {
		return updateError(err)
	}
	a.out.OK(msg.T("update.done"), current, release.Version, a.tildify(self))
	return nil
}

// self is the file this program runs from, links resolved.
func (a *app) self() (string, error) {
	executable := a.executable
	if executable == nil {
		executable = os.Executable
	}
	path, err := executable()
	if err != nil {
		return "", err
	}
	if resolved, err := filepath.EvalSymlinks(path); err == nil {
		path = resolved
	}
	return path, nil
}
