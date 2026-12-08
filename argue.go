package argue

import (
	"flag"
	"os"
)

type Cmd struct {
	// Any user defined string can be a command
	Commands []string
	// Flags are processed by the Go standard library.
	Flags *flag.FlagSet
	// Define expected behavior
	Run func(args []string) error

	IsActive bool
	hasRun   bool

	KillOnError bool

	Cmds []*Cmd
}

func NewRootCmd() *Cmd {
	return &Cmd{
		IsActive: true,
		Run: func(args []string) error {
			return nil
		},
	}
}

func RunCmds(rootCmd *Cmd) {
	RunCmdsWithArgs(rootCmd, os.Args[1:])
}

// TODO: Isolate highest level kill return for better error messaging
func RunCmdsWithArgs(rootCmd *Cmd, args []string) error {

	if rootCmd.Commands != nil {
		rootCmd.IsActive = read(rootCmd, args)
	}
	if !rootCmd.IsActive {
		return nil
	}

	if rootCmd.Flags != nil {
		err := rootCmd.Flags.Parse(args)
		if rootCmd.KillOnError && err != nil {
			panic(err)
		}
		if err != nil {
			return err
		}
	}

	err := rootCmd.Run(args)
	if rootCmd.KillOnError && err != nil {
		return err
	}
	rootCmd.hasRun = true

	if rootCmd.KillOnError || err != nil {
		panic(err)
	}

	for _, subCmd := range rootCmd.Cmds {
		RunCmdsWithArgs(subCmd, args)
	}

	return nil
}

func read(cmd *Cmd, args []string) bool {

	// TODO: better algorithm...
	for _, arg := range args {
		for _, c := range cmd.Commands {

			if arg == c {
				return true
			}
		}
	}

	return false

}
