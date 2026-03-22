package cmd

import (
	"encoding/json"
	"fmt"
	"os"
)

// Exit codes per design doc section 10.19.
const (
	ExitOK              = 0
	ExitValidationError = 1
	ExitInvalidInput    = 2
	ExitRepoStateError  = 3
	ExitMutationError   = 4
	ExitInternalError   = 5
)

// Envelope is the standard JSON output format per design doc section 10.20.
type Envelope struct {
	OK       bool     `json:"ok"`
	Command  string   `json:"command"`
	Version  string   `json:"version"`
	Data     any      `json:"data"`
	Warnings []string `json:"warnings"`
	Errors   []string `json:"errors"`
}

func printJSON(v any) {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	enc.Encode(v)
}

func exitError(code int, format string, args ...any) {
	fmt.Fprintf(os.Stderr, "Error: "+format+"\n", args...)
	os.Exit(code)
}

func envelope(command string, data any) Envelope {
	return Envelope{
		OK:       true,
		Command:  command,
		Version:  "v1",
		Data:     data,
		Warnings: []string{},
		Errors:   []string{},
	}
}

func errorEnvelope(command string, errs []string) Envelope {
	return Envelope{
		OK:       false,
		Command:  command,
		Version:  "v1",
		Data:     nil,
		Warnings: []string{},
		Errors:   errs,
	}
}
