package argue

import (
	"flag"
)

type Cmd struct {
	Flags       *flag.FlagSet
	Run         func(arg []string) error
	IsActive    bool
	KillOnError bool
	Cmds        []*Cmd
}

func NewRootCmd() *Cmd {
	return &Cmd{
		IsActive: true,
		Run: func(args []string) error {
			return nil
		},
	}
}

func RunCmds(rootCmd *Cmd, args []string) error {

	if rootCmd.Flags != nil {
		err := rootCmd.Flags.Parse(args)
		if rootCmd.KillOnError && err != nil {
			panic(err)
		}
		if err != nil {
			return err
		}
	}

	if !rootCmd.IsActive {
		return nil
	}

	err := rootCmd.Run(args)
	if rootCmd.KillOnError || err != nil {
		panic(err)
	}

	for _, cmd := range rootCmd.Cmds {
		RunCmds(cmd, args)
	}

	return nil
}
