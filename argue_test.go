package argue

import (
	"errors"
	"fmt"
	"testing"
	"time"
)

func TestSingleCommandExecution(t *testing.T) {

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

			testCmdIsRun := false
			test.testCmd.Run = func(args []string) error {
				testCmdIsRun = true
				return nil
			}
			testRootIsRun := false
			test.rootCmd.Run = func(args []string) error {
				testRootIsRun = true
				return nil
			}
			test.rootCmd.AddCmd(&test.testCmd)

			a := Argue{}
			err := a.RunWithArgs(&test.rootCmd, test.args)

			if test.wantRun {
				if err != nil {
					t.Errorf("unexpected error on command: %v", err)
				}
				if !testRootIsRun {
					t.Error("expected root command was not invoked")
				}
				if !testCmdIsRun {
					t.Error("expected command was not set active")
				}
			} else {
				if err == nil {
					t.Error("expected error on invalid command")
				}
				if testRootIsRun {
					t.Error("expected root command should have been invoked")
				}
				if testCmdIsRun {
					t.Error("expected command should have been invoked")
				}
			}
		})
	}
}

// TODO: Only testing positions is not enough.
// TODO: Flags need error positions
func TestCommandParsing(t *testing.T) {

	tests := []struct {
		name    string
		args    []string
		errPos  []int
		wantErr bool
	}{
		{
			name:    "all valid commands",
			args:    []string{"one", "two", "three"},
			wantErr: false,
		},
		{
			name:    "all invalid commands",
			args:    []string{"three", "two", "one"},
			errPos:  []int{0, 1, 2},
			wantErr: true,
		},
		{
			name:    "invalid second command",
			args:    []string{"one", "zee"},
			errPos:  []int{1},
			wantErr: true,
		},
		{
			name:    "duplicate second command",
			args:    []string{"one", "one"},
			errPos:  []int{1},
			wantErr: true,
		},
		{
			name:    "invalid third command",
			args:    []string{"one", "two", "one"},
			errPos:  []int{2},
			wantErr: true,
		},
		{
			name:    "duplicate third command",
			args:    []string{"one", "two", "two"},
			errPos:  []int{2},
			wantErr: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {

			root := Command{}
			cmd1 := createTestCmd("one", "o")
			cmd2 := createTestCmd("two", "t")
			// Unused leaf commands should not impact anything
			cmd3 := createTestCmd("three", "th")

			root.AddCmd(&cmd1)
			cmd1.AddCmd(&cmd2, &cmd3)
			cmd2.AddCmd(&cmd3)

			a := Argue{}

			err := a.RunWithArgs(&root, test.args)

			if test.wantErr {

				if err == nil {
					t.Fatalf("expected error for flag test args: %s", test.args)
				}

				parseErrors := err.Unwrap()
				if len(err.Unwrap()) != len(test.errPos) {
					t.Errorf("invalid number of expected errors wnt: %d got: %d, err: %v",
						len(test.errPos), len(err.Unwrap()), err)
				} else {
					for i, pos := range test.errPos {
						argError := parseErrors[i]
						if pErr, ok := errors.AsType[*parseError](argError); ok {
							if pErr.pos != pos {
								fmt.Printf("error did not contain correct position %v\n", argError)
							}
						}
					}
				}

				return
			}

			if !test.wantErr && err != nil {
				t.Fatalf("unexpected error(s) for command parse test: %s err: %v", test.args, err)
			}
		})
	}
}

func TestFlagParsing(t *testing.T) {

	tests := []struct {
		name      string
		args      []string
		wantRoot  bool
		wantFirst bool
		wantSub   bool
	}{
		{
			name:     "all commands flags",
			args:     []string{"-t=5000", "one", "-t=true", "two", "-t=learning"},
			wantRoot: true, wantFirst: true, wantSub: true,
		},
		{
			name:     "first command flag only",
			args:     []string{"one", "-t=true", "two"},
			wantRoot: false, wantFirst: true, wantSub: false,
		},
		{
			name:     "sub command flag only",
			args:     []string{"one", "two", "-t=learning"},
			wantRoot: false, wantFirst: false, wantSub: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {

			rootDefault := 1
			firstDefault := false
			subDefault := "default value"

			root := Command{}
			var rootFlag int
			root.Flags().IntVar(&rootFlag, "test", rootDefault, "t", "test flag for root command")

			cmd1 := createTestCmd("one", "o")
			var flagOne bool
			// var unusedFlagOn string

			cmd1.Flags().BoolVar(&flagOne, "test", firstDefault, "t", "test flag for first command")
			// StringFlag(&unusedFlagOn, "unused", "unused", "u", "test flag for first command that should not be used")

			// if the command name "t" looks identical to the flag "-t" the system will still detect the difference.
			cmd2 := createTestCmd("two", "t")
			var flagTwo string
			cmd2.Flags().StringVar(&flagTwo, "test", subDefault, "t", "test flag for first subcommand")

			// Unused leaf command should not impact anything
			cmd3 := createTestCmd("three", "t")

			root.AddCmd(&cmd1, &cmd3)
			cmd1.AddCmd(&cmd2, &cmd3)
			cmd2.AddCmd(&cmd3)

			a := Argue{}

			if err := a.RunWithArgs(&root, test.args); err != nil {
				t.Fatalf("unexpected error for flag test args: %s err: %v", test.args, err)
			}

			if test.wantRoot && rootFlag != 5000 {
				t.Errorf("root command flag was not parsed: %d", rootFlag)
			}
			if !test.wantRoot && rootFlag != rootDefault {
				t.Errorf("root command flag was not defaulted: %d", rootFlag)
			}

			if test.wantFirst && flagOne != true {
				t.Errorf("first command flag was not parsed: %t", flagOne)
			}
			if !test.wantFirst && flagOne != firstDefault {
				t.Errorf("first command flag was not defaulted: %t", flagOne)
			}

			if test.wantSub && flagTwo != "learning" {
				t.Errorf("subcommand flag was not parsed: %s", flagTwo)
			}
			if !test.wantSub && flagTwo != subDefault {
				t.Errorf("subcommand flag was not defaulted: %s", flagTwo)
			}
		})
	}
}

func TestOptionalAsyncSuccess(t *testing.T) {

	root := Command{}

	cmd1 := createTestCmd("test1", "t1")
	cmd1IsRun := false
	cmd1.Run = func(args []string) error {
		cmd1IsRun = true
		return nil
	}
	cmd1.IsAsync = true

	cmd2 := createTestCmd("test2", "t2")
	cmd2IsRun := false
	cmd2.Run = func(args []string) error {
		cmd2IsRun = true
		return nil
	}
	cmd2.IsAsync = true

	root.AddCmd(&cmd1)
	cmd1.AddCmd(&cmd2)

	dt := time.Now()

	t.Run("optional async prototype test", func(t *testing.T) {

		a := Argue{}
		err := a.RunWithArgs(&root, []string{"test1", "test2"})

		if err != nil {
			t.Errorf("unexpected error while testing optional async %v", err)
		}
		if !cmd1IsRun {
			t.Errorf("cmd1 was not run in async test")
		}
		if !cmd2IsRun {
			t.Errorf("cmd2 was not run in async test")
		}
	})

	end := time.Since(dt)

	fmt.Printf("time %s", end)

}

func TestOptionalAsyncFailure(t *testing.T) {

	root := Command{}

	cmd1 := createTestCmd("test1", "t1")
	cmd1.IsAsync = true

	cmd2 := createTestCmd("test2", "t2")
	cmd2.Run = func(args []string) error {
		return fmt.Errorf("command 2 test failure")
	}
	cmd2.IsAsync = true

	root.AddCmd(&cmd1)
	cmd1.AddCmd(&cmd2)

	t.Run("optional async prototype test", func(t *testing.T) {

		a := Argue{}

		err := a.RunWithArgs(&root, []string{"test1", "test2"})

		if err == nil {
			t.Errorf("expected error while testing optional async")
		}
	})

}

func createTestCmd(name string, short string) Command {
	return Command{
		CommandIds: []string{name, short},
		Run:        func(args []string) error { return nil },
	}
}
