package argue

import (
	"testing"
)

func TestSingleCommand(t *testing.T) {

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
			test.rootCmd.AddCmd(&test.testCmd)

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
					t.Error("expected command was not set active")
				}
				if !test.testCmd.isProcessed {
					t.Errorf("expected command was not invoked")
				}
			} else {
				if err == nil {
					t.Fatal("expected error on invalid command")
				}
				if test.testCmd.isActive {
					t.Error("expected command should not be set active")
				}
				if test.testCmd.isProcessed {
					t.Error("expected command should not be invoked")
				}
			}
		})
	}
}

func TestHierarchy(t *testing.T) {
	a := Argue{}

	// root command
	root := Command{}
	var rootFlag int
	root.AddFlag(&rootFlag, "test", 1, "t", "test flag for root command")

	// first command
	cmd1 := createTestCmd("one", "o")
	var flagOne bool
	cmd1.AddFlag(&flagOne, "test", false, "t", "test flag for first command")

	// subcommand
	cmd2 := createTestCmd("two", "t")
	var flagTwo string
	cmd2.AddFlag(&flagTwo, "test", "default value", "t", "test flag for first subcommand")

	cmd3 := createTestCmd("three", "th")

	root.AddCmd(&cmd1)
	cmd1.AddCmd(&cmd2)
	cmd2.AddCmd(&cmd3)

	t.Run("Flags", func(t *testing.T) {
		err := a.RunWithArgs(&root, []string{"-t=5000", "one", "three", "-t=true", "two", "-t=learning", "three", "two"})
		if err == nil {
			t.Errorf("invalid syntax should have produced error")
		}
	})
}

func TestFlags(t *testing.T) {

	a := Argue{}

	// root command
	root := Command{}
	var rootFlag int
	root.AddFlag(&rootFlag, "test", 1, "t", "test flag for root command")

	// first command
	cmd1 := createTestCmd("one", "o")
	var flagOne bool
	cmd1.AddFlag(&flagOne, "test", false, "t", "test flag for first command")

	// subcommand
	cmd2 := createTestCmd("two", "t")
	var flagTwo string
	cmd2.AddFlag(&flagTwo, "test", "default value", "t", "test flag for first subcommand")

	root.AddCmd(&cmd1)
	cmd1.AddCmd(&cmd2)

	t.Run("Flags", func(t *testing.T) {
		a.RunWithArgs(&root, []string{"-t=5000", "one", "-t=true", "two", "-t=learning"})
		if rootFlag != 5000 {
			t.Error("root command flag was not parsed")
		}
		if flagOne != true {
			t.Error("first command flag was not parsed")
		}
		if flagTwo != "learning" {
			t.Error("subcommand flag was not parsed")
		}
	})
}

func createTestCmd(name string, short string) Command {
	return Command{
		CommandIds: []string{name, short},
		Run:        func(args []string) error { return nil },
	}
}
