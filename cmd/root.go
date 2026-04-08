package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/charmbracelet/huh"
	"github.com/spf13/cobra"
	"golang.org/x/term"

	"github.com/akarachen/tav/internal/versioner"
)

var (
	bumpDir         string
	bumpPackageJSON string
	bumpCargoTOML   string
	bumpTauriConfig string
)

var rootCmd = &cobra.Command{
	Use:           "tav <patch|minor|major|alpha|beta>",
	Short:         "Bump and sync versions in a Tauri project",
	SilenceUsage:  true,
	SilenceErrors: true,
	Args:          cobra.MatchAll(cobra.ExactArgs(1), cobra.OnlyValidArgs),
	ValidArgs:     []string{"patch", "minor", "major", "alpha", "beta"},
	RunE: func(cmd *cobra.Command, args []string) error {
		baseDir, err := filepath.Abs(bumpDir)
		if err != nil {
			return fmt.Errorf("resolve base dir: %w", err)
		}

		paths, err := versioner.ResolvePaths(
			baseDir,
			bumpPackageJSON,
			bumpCargoTOML,
			bumpTauriConfig,
		)
		if err != nil {
			return err
		}

		result, err := versioner.BumpProject(paths, args[0])
		if err != nil {
			return err
		}

		out := cmd.OutOrStdout()
		fmt.Fprintf(out, "%s -> %s\n", result.OldVersion, result.NewVersion)
		for _, path := range result.Updated {
			fmt.Fprintf(out, "updated %s\n", path)
		}
		for _, skip := range result.Skipped {
			fmt.Fprintf(out, "skipped %s (%s)\n", skip.Path, skip.Reason)
		}
		if !term.IsTerminal(int(os.Stdout.Fd())) {
			return nil
		}

		var doTag bool
		if err := huh.NewConfirm().
			Title(fmt.Sprintf("Create git tag v%s?", result.NewVersion)).
			Value(&doTag).
			Run(); err != nil {
			return err
		}
		if !doTag {
			return nil
		}

		tag := "v" + result.NewVersion
		if out, err := exec.Command("git", "tag", tag).CombinedOutput(); err != nil {
			return fmt.Errorf("git tag: %s", out)
		}
		fmt.Fprintf(cmd.OutOrStdout(), "tagged %s\n", tag)

		var doPush bool
		if err := huh.NewConfirm().
			Title(fmt.Sprintf("Push tag %s to remote?", tag)).
			Value(&doPush).
			Run(); err != nil {
			return err
		}
		if !doPush {
			return nil
		}

		if out, err := exec.Command("git", "push", "origin", tag).CombinedOutput(); err != nil {
			return fmt.Errorf("git push tag: %s", out)
		}
		fmt.Fprintf(cmd.OutOrStdout(), "pushed %s\n", tag)
		return nil
	},
}

func init() {
	rootCmd.Flags().StringVar(&bumpDir, "dir", ".", "Base directory of the Tauri project")
	rootCmd.Flags().StringVar(&bumpPackageJSON, "package-json", "", "Path to package.json")
	rootCmd.Flags().StringVar(&bumpCargoTOML, "cargo-toml", "", "Path to Cargo.toml")
	rootCmd.Flags().StringVar(&bumpTauriConfig, "tauri-conf", "", "Path to tauri.conf.json")
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
