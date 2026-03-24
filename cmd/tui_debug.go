package cmd

import (
	"fmt"
	"os"
	"time"

	"github.com/hsaksela/intent/tui"
	"github.com/spf13/cobra"
)

var tuiDebugCmd = &cobra.Command{
	Use:   "tui-debug",
	Short: "Render the full TUI into a synthetic terminal buffer",
	Run: func(cmd *cobra.Command, args []string) {
		r := openRepo()

		width, _ := cmd.Flags().GetInt("width")
		height, _ := cmd.Flags().GetInt("height")
		keys, _ := cmd.Flags().GetStringArray("key")
		keepANSI, _ := cmd.Flags().GetBool("ansi")
		annotate, _ := cmd.Flags().GetBool("annotate-lines")
		timeoutMS, _ := cmd.Flags().GetInt("cmd-timeout-ms")
		maxDepth, _ := cmd.Flags().GetInt("max-cmd-depth")

		out, err := tui.RenderDebugSnapshot(r, tui.DebugOptions{
			Width:         width,
			Height:        height,
			Keys:          keys,
			KeepANSI:      keepANSI,
			AnnotateLines: annotate,
			CmdTimeout:    time.Duration(timeoutMS) * time.Millisecond,
			MaxCmdDepth:   maxDepth,
		})
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(ExitInvalidInput)
		}

		fmt.Print(out)
		if out == "" || out[len(out)-1] != '\n' {
			fmt.Println()
		}
	},
}

func init() {
	tuiDebugCmd.Flags().Int("width", 80, "synthetic terminal width")
	tuiDebugCmd.Flags().Int("height", 24, "synthetic terminal height")
	tuiDebugCmd.Flags().StringArray("key", nil, "synthetic key to feed after initial render (repeatable)")
	tuiDebugCmd.Flags().Bool("ansi", false, "keep ANSI styling in output")
	tuiDebugCmd.Flags().Bool("annotate-lines", false, "annotate output lines with their measured widths")
	tuiDebugCmd.Flags().Int("cmd-timeout-ms", 10, "maximum time to wait for a returned command")
	tuiDebugCmd.Flags().Int("max-cmd-depth", 16, "maximum recursive command depth to follow")
	rootCmd.AddCommand(tuiDebugCmd)
}
