package argue

import (
	"errors"
	"fmt"
	"testing"
	"time"
)

func TestSingleCommandExecution(t *testing.T) {

	argue := Argue{}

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

			preIsRun := false
			argue.PreRun = func(args []string) error {
				preIsRun = true
				return nil
			}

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
			test.rootCmd.Add(&test.testCmd)

			err := argue.RunWithArgs(&test.rootCmd, test.args)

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
				if !preIsRun {
					t.Error("expected preRun function execution")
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
				if preIsRun {
					t.Error("preRun function should not have executed")
				}
			}
		})
	}
}

func TestCommandParsing(t *testing.T) {

	tests := []struct {
		name   string
		args   []string
		errPos []int
	}{
		{
			name: "all valid commands",
			args: []string{"one", "two", "three"},
		},
		{
			name:   "all invalid commands",
			args:   []string{"three", "two", "one"},
			errPos: []int{0},
		},
		{
			name:   "invalid second command",
			args:   []string{"one", "zee"},
			errPos: []int{1},
		},
		{
			name:   "duplicate second command",
			args:   []string{"one", "one"},
			errPos: []int{1},
		},
		{
			name:   "invalid third command",
			args:   []string{"one", "two", "one"},
			errPos: []int{2},
		},
		{
			name:   "duplicate third command",
			args:   []string{"one", "two", "two"},
			errPos: []int{2},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {

			root := Command{}
			cmd1 := createTestCmd("one", "o")
			cmd2 := createTestCmd("two", "t")
			// Unused leaf commands should not impact anything
			cmd3 := createTestCmd("three", "th")

			root.Add(&cmd1)
			cmd1.Add(&cmd2, &cmd3)
			cmd2.Add(&cmd3)

			parser := newParser(&root, newTokenizer(&root, test.args))

			parser.parseArguments()
			parseErrors := parser.errs.Unwrap()

			if len(test.errPos) > 0 {
				if len(parseErrors) != len(test.errPos) {
					t.Errorf("invalid number of expected errors wnt: %d, got: %d\nerror(s):\n%v", len(test.errPos), len(parseErrors), parser.errs)
					return
				}

				for i, pos := range test.errPos {
					argError := parseErrors[i]
					parseErr, ok := errors.AsType[*parseError](argError)
					if !ok {
						t.Errorf("error did not contain expected diagnostic data: %v", argError)
						return
					}
					if parseErr.pos != pos {
						t.Errorf("error did not contain correct position wnt: %d, got: %d, err: %v\n", pos, parseErr.pos, argError)
						return
					}
				}
			}

			if len(test.errPos) == 0 && len(parseErrors) > 0 {
				t.Fatalf("unexpected error(s) for command parse test: %s err: %v", test.args, parseErrors)
			}
		})
	}
}

func TestFlagParsing(t *testing.T) {

	argue := Argue{}

	tests := []struct {
		name      string
		args      []string
		wantRoot  bool
		wantFirst bool
		wantSub   bool
	}{
		{
			name:     "all valid commands flags",
			args:     []string{"-t=5000", "one", "-t=true", "two", "-t2=learning"},
			wantRoot: true, wantFirst: true, wantSub: true,
		},
		{
			name:     "all valid commands flags with white space consumed",
			args:     []string{"-t=5000", "    ", "   ", "one", "-t=true", " ", "two", "", "                        ", "-t2=learning"},
			wantRoot: true, wantFirst: true, wantSub: true,
		},
		{
			name:     "all valid commands flags with escape characters consumed",
			args:     []string{"-t=5000", "\r", "\t\r", "\r\t", "\t", "one", "-t=true", "\n\n", "two", "     \n\n      \r       ", "-t2=learning"},
			wantRoot: true, wantFirst: true, wantSub: true,
		},
		{
			name:     "all valid commands flags split with assignment",
			args:     []string{"-t", "=", "5000", "one", "-t", "=", "true", "two", "-t2", "=", "learning"},
			wantRoot: true, wantFirst: true, wantSub: true,
		},
		{
			name:     "all valid commands flags spaced without assignment",
			args:     []string{"-t", "5000", "one", "-t", "true", "two", "-t2", "learning"},
			wantRoot: true, wantFirst: true, wantSub: true,
		},
		{
			name:     "first command flag only",
			args:     []string{"one", "-t=true", "two"},
			wantRoot: false, wantFirst: true, wantSub: false,
		},
		{
			name:     "sub command flag only",
			args:     []string{"one", "two", "-t2=learning"},
			wantRoot: false, wantFirst: false, wantSub: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {

			rootDefault := 1
			firstDefault := false
			subDefault := "default value"
			// unused flag with same value on diff commands should still work
			var unusedFlagOn string

			root := Command{}
			var rootFlag int
			root.Flags().
				AddFlagVar(&rootFlag, "test", rootDefault, "t", "test flag for root command").
				AddFlagVar(&unusedFlagOn, "unused", "unused default", "u", "unused")

			cmd1 := createTestCmd("one", "o")
			var flagOne bool
			cmd1.Flags().
				AddFlagVar(&flagOne, "test", firstDefault, "t", "test flag for first command").
				AddFlagVar(&unusedFlagOn, "unused", "unused default", "u", "unused")

			// should still if the command name "t2" looks identical to the flag "-t2"
			cmd2 := createTestCmd("two", "t2")
			var flagTwo string
			cmd2.Flags().
				AddFlagVar(&flagTwo, "test", subDefault, "t2", "test flag for first subcommand").
				AddFlagVar(&unusedFlagOn, "unused", "unused default", "u", "unused")

			// Unused leaf command should not impact anything
			cmd3 := createTestCmd("three", "t3")

			root.Add(&cmd1, &cmd3)
			cmd1.Add(&cmd2, &cmd3)
			cmd2.Add(&cmd3)

			if err := argue.RunWithArgs(&root, test.args); err != nil {
				t.Errorf("unexpected error for flag test args: %s err:\n%v", test.args, err)
				return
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

	root.Add(&cmd1)
	cmd1.Add(&cmd2)

	dt := time.Now()

	t.Run("optional async prototype test", func(t *testing.T) {

		argue := Argue{}
		err := argue.RunWithArgs(&root, []string{"test1", "test2"})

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

	root.Add(&cmd1)
	cmd1.Add(&cmd2)

	t.Run("optional async prototype test", func(t *testing.T) {

		argue := Argue{}

		err := argue.RunWithArgs(&root, []string{"test1", "test2"})

		if err == nil {
			t.Errorf("expected error while testing optional async")
		}
	})

}

func createTestCmd(names ...string) Command {
	return Command{
		Names: names,
		Run:   func(args []string) error { return nil },
	}
}
