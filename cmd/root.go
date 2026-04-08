package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/charmbracelet/huh"
	"github.com/charmbracelet/lipgloss"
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

var (
	styleOldVer  = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
	styleArrow   = lipgloss.NewStyle().Foreground(lipgloss.Color("99")).Bold(true)
	styleNewVer  = lipgloss.NewStyle().Foreground(lipgloss.Color("212")).Bold(true)
	styleCheck   = lipgloss.NewStyle().Foreground(lipgloss.Color("76"))
	styleDash    = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
	styleDir     = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
	styleFile    = lipgloss.NewStyle().Foreground(lipgloss.Color("255"))
	styleReason  = lipgloss.NewStyle().Foreground(lipgloss.Color("240")).Italic(true)
	styleTag     = lipgloss.NewStyle().Foreground(lipgloss.Color("141")).Bold(true)
	styleSuccess = lipgloss.NewStyle().Foreground(lipgloss.Color("76"))
)

func renderPath(full string) string {
	dir := filepath.Dir(full)
	base := filepath.Base(full)
	if dir == "." {
		return styleFile.Render(base)
	}
	return styleDir.Render(dir+"/") + styleFile.Render(base)
}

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

		fmt.Fprintf(out, "\n  %s  %s  %s\n\n",
			styleOldVer.Render(result.OldVersion),
			styleArrow.Render("→"),
			styleNewVer.Render(result.NewVersion),
		)

		for _, path := range result.Updated {
			fmt.Fprintf(out, "  %s  %s\n",
				styleCheck.Render("✓"),
				renderPath(path),
			)
		}
		for _, skip := range result.Skipped {
			fmt.Fprintf(out, "  %s  %s  %s\n",
				styleDash.Render("–"),
				renderPath(skip.Path),
				styleReason.Render("("+skip.Reason+")"),
			)
		}
		fmt.Fprintln(out)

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
		if tagOut, err := exec.Command("git", "tag", tag).CombinedOutput(); err != nil {
			return fmt.Errorf("git tag: %s", tagOut)
		}
		fmt.Fprintf(out, "  %s  tagged %s\n",
			styleSuccess.Render("✓"),
			styleTag.Render(tag),
		)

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

		if pushOut, err := exec.Command("git", "push", "origin", tag).CombinedOutput(); err != nil {
			return fmt.Errorf("git push tag: %s", pushOut)
		}
		fmt.Fprintf(out, "  %s  pushed %s\n",
			styleSuccess.Render("✓"),
			styleTag.Render(tag),
		)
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
