package argue

import (
	"testing"
)

func TestCommand(t *testing.T) {

	tests := []struct {
		name string

		rootCmd Command
		testCmd Command

		args    []string
		wantRun bool
	}{
		{
			name:    "exec known first command id",
			rootCmd: Command{},
			testCmd: createTestCmd("build", "b"),
			args:    []string{"build"},
			wantRun: true,
		},
		{
			name:    "exec known alternate command id",
			rootCmd: Command{},
			testCmd: createTestCmd("build", "b"),
			args:    []string{"b"},
			wantRun: true,
		},
		{
			name:    "should not exec unknown command",
			rootCmd: Command{},
			testCmd: createTestCmd("build", "b"),
			args:    []string{"random"},
			wantRun: false,
		},
		{
			name:    "should not exec known first command id when unknown command is present",
			rootCmd: Command{},
			testCmd: createTestCmd("build", "b"),
			args:    []string{"build random"},
			wantRun: false,
		},
		{
			name:    "should not exec known alternate command id when unknown command is present",
			rootCmd: Command{},
			testCmd: createTestCmd("build", "b"),
			args:    []string{"b random"},
			wantRun: false,
		},
		{
			name:    "should not exec known command when duplicate alternate command id is present",
			rootCmd: Command{},
			testCmd: createTestCmd("build", "b"),
			args:    []string{"build b"},
			wantRun: false,
		},
		{
			name:    "should not exec known command when duplicate command id is present",
			rootCmd: Command{},
			testCmd: createTestCmd("build", "b"),
			args:    []string{"build build"},
			wantRun: false,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {

			argue := Argue{}
			test.rootCmd.AddCommand(&test.testCmd)

			err := argue.RunWithArgs(&test.rootCmd, test.args)

			if !test.rootCmd.isActive {
				t.Error("root cmd should be true by default")
			}
			if test.wantRun {
				if err != nil {
					t.Fatalf("unexpected error on command: %v", err)
				}
				if !test.rootCmd.isProcessed {
					t.Error("expected root command was not invoked")
				}
				if !test.testCmd.isActive {
					t.Error("expected subcommand was not set active")
				}
				if !test.testCmd.isProcessed {
					t.Errorf("expected subcommand was not invoked")
				}
			} else {
				if err == nil {
					t.Fatal("expected error on invalid command")
				}
				if test.testCmd.isActive {
					t.Error("expected subcommand should not be set active")
				}
				if test.testCmd.isProcessed {
					t.Error("expected subcommand should not be invoked")
				}
			}
		})
	}
}

func createTestCmd(name string, short string) Command {

	// buildFlagSet := flag.NewFlagSet("build cmds", flag.ContinueOnError)

	buildCmd := Command{
		CommandIds: []string{name, short},
		// Flags:      nil,
		Run: func(args []string) error {
			return nil
		},
	}

	// buildFlagSet.BoolVar(&buildCmd.IsActive, name, false, "test cmd")
	// buildFlagSet.BoolVar(&buildCmd.IsActive, short, false, "test cmd short")

	return buildCmd
}
