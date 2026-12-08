package argue

import (
	"testing"
)

func TestCommand(t *testing.T) {

	tests := []struct {
		name    string
		rootCmd *Cmd
		testCmd *Cmd

		args    []string
		wantRun bool
	}{
		{
			name:    "exec short",
			rootCmd: NewRootCmd(),
			testCmd: createTestCmd("build", "b"),
			args:    []string{"b"},
			wantRun: true,
		},
		{
			name:    "exec long",
			rootCmd: NewRootCmd(),
			testCmd: createTestCmd("build", "b"),
			args:    []string{"build"},
			wantRun: true,
		},

		{
			name:    "no exec",
			rootCmd: NewRootCmd(),
			testCmd: createTestCmd("build", "b"),
			args:    []string{"random"},
			wantRun: false,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {

			rootCmd := test.rootCmd
			rootCmd.Cmds = append(rootCmd.Cmds, test.testCmd)

			err := RunCmdsWithArgs(test.rootCmd, test.args)
			if err != nil && test.wantRun {
				t.Error("unexpected error on command %w", err)
			}
			if !rootCmd.IsActive {
				t.Error("root cmd should be true by default")
			}
			if test.wantRun {
				if !rootCmd.hasRun {
					t.Error("expected root command was not invoked")
				}
				if !test.testCmd.hasRun {
					t.Error("expected subcommand was not invoked")
				}
				if !test.testCmd.IsActive {
					t.Error("expected subcommand was not set active")
				}
			}
		})
	}
}

func TestMultiCommands(t *testing.T) {

	tests := []struct {
		name     string
		rootCmd  *Cmd
		testCmds []*Cmd

		args    []string
		wantRun bool
	}{
		{
			name:    "multi long exec",
			rootCmd: NewRootCmd(),
			testCmds: []*Cmd{
				createTestCmd("build", "b"),
				createTestCmd("serve", "s"),
			},
			args:    []string{"build", "serve"},
			wantRun: true,
		},
		{
			name:    "multi short exec",
			rootCmd: NewRootCmd(),
			testCmds: []*Cmd{
				createTestCmd("build", "b"),
				createTestCmd("serve", "s"),
			},
			args:    []string{"b", "s"},
			wantRun: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {

			rootCmd := test.rootCmd
			rootCmd.Cmds = append(rootCmd.Cmds, test.testCmds...)

			RunCmdsWithArgs(rootCmd, test.args)

			if !rootCmd.IsActive {
				t.Error("root cmd should be true by default")
			}

			for _, cmd := range test.testCmds {
				if !test.wantRun {
					continue
				}
				if !cmd.IsActive {
					t.Errorf("expected command was not set active %s", cmd.Commands)
				}
				if !cmd.hasRun {
					t.Errorf("expected command was not run %s", cmd.Commands)
				}
			}
		})
	}
}

func createTestCmd(name string, short string) *Cmd {

	// buildFlagSet := flag.NewFlagSet("build cmds", flag.ContinueOnError)

	buildCmd := Cmd{
		Commands: []string{name, short},
		Flags:    nil,
		Run: func(args []string) error {
			return nil
		},
	}

	// buildFlagSet.BoolVar(&buildCmd.IsActive, name, false, "test cmd")
	// buildFlagSet.BoolVar(&buildCmd.IsActive, short, false, "test cmd short")

	return &buildCmd
}
