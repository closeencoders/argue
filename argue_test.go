package argue

import (
	"flag"
	"testing"
)

func TestCommand(t *testing.T) {

	tests := []struct {
		name    string
		rootCmd *Cmd
		testCmd *Cmd

		flags   []string
		wantRun bool
	}{
		{
			name:    "exec short",
			rootCmd: NewRootCmd(),
			testCmd: createTestCmd("build", "b"),
			flags:   []string{"-b"},
			wantRun: true,
		},
		{
			name:    "exec long",
			rootCmd: NewRootCmd(),
			testCmd: createTestCmd("build", "b"),
			flags:   []string{"-build"},
			wantRun: true,
		},
		{
			name:    "no exec",
			rootCmd: NewRootCmd(),
			testCmd: createTestCmd("build", "b"),
			flags:   []string{"-random"},
			wantRun: false,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {

			rootCmd := test.rootCmd
			rootCmd.Cmds = append(rootCmd.Cmds, test.testCmd)

			err := RunCmds(test.rootCmd, test.flags)

			if err != nil && test.wantRun {
				t.Error("unexpected error on command %w", err)
			}
			if !rootCmd.IsActive {
				t.Error("root cmd should be true by default")
			}
			if test.testCmd.IsActive != test.wantRun {
				t.Error("expected command was not invoked")
			}
		})
	}
}

func createTestCmd(name string, short string) *Cmd {

	buildFlagSet := flag.NewFlagSet("build cmds", flag.ContinueOnError)
	buildCmd := Cmd{
		Flags: buildFlagSet,
		Run: func(args []string) error {
			return nil
		},
	}

	buildFlagSet.BoolVar(&buildCmd.IsActive, name, false, "test cmd")
	buildFlagSet.BoolVar(&buildCmd.IsActive, short, false, "test cmd short")

	return &buildCmd
}
