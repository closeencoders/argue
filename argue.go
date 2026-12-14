package argue

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
)

type Argue struct {
	KillOnInvalidCmd bool
	KillOnExecError  bool
}

type Command struct {
	CommandIds []string
	commands   []*Command

	Run func(args []string) error

	flags *flag.FlagSet

	isProcessed bool
	isActive    bool
	isRun       bool
}

type foundCmd struct {
	foundId      string
	foundFlagIds []string
	command      *Command
}

var commandMap map[string]*Command

func (c *Command) AddCommand(commands ...*Command) {
	if commandMap == nil {
		commandMap = make(map[string]*Command)
	}
	for _, command := range commands {
		if len(command.CommandIds) == 0 {
			panic("command must have ids to be invoked")
		}
		c.commands = append(c.commands, command)
		for _, cid := range command.CommandIds {
			commandMap[cid] = command
		}
	}
}

func (c *Command) AddFlag[T any](value *T, long string, defValue T, short string, usage string) {

	if c.flags == nil {
		flagSetName := "root"
		if len(c.CommandIds) > 0 {
			flagSetName = c.CommandIds[0]
		}
		c.flags = flag.NewFlagSet(flagSetName, flag.ContinueOnError)
		c.flags.SetOutput(io.Discard)
	}

	switch v := any(value).(type) {
	case *string:
		def := any(defValue).(string)
		c.flags.StringVar(v, long, def, usage)
		c.flags.StringVar(v, short, def, usage)

	case *bool:
		def := any(defValue).(bool)
		c.flags.BoolVar(v, long, def, usage)
		c.flags.BoolVar(v, short, def, usage)

	case *int:
		def := any(defValue).(int)
		c.flags.IntVar(v, long, def, usage)
		c.flags.IntVar(v, short, def, usage)

	default:
		// TODO:
		panic("invalid flag")
	}
}

func (a *Argue) Run(rootCmd *Command) error {
	return a.RunWithArgs(rootCmd, os.Args[1:])
}

func (a *Argue) RunWithArgs(rootCmd *Command, args []string) error {
	err := a.processCommands(rootCmd, args)
	clear(commandMap)
	return err
}

func (a *Argue) processCommands(rootCmd *Command, args []string) error {

	if rootCmd == nil {
		return fmt.Errorf("empty commands")
	}
	if len(args) == 0 {
		return fmt.Errorf("empty args")
	}

	rootCmd.isActive = true

	fCmds := make([]*foundCmd, 0, len(args)+1)
	fCmds = append(fCmds, &foundCmd{foundId: "root", command: rootCmd})
	cmdErrors := []error{}
	cmdPos := 0

	for argPos, arg := range args {

		if a.KillOnInvalidCmd && len(cmdErrors) > 0 {
			break
		}

		prevFCmd := fCmds[cmdPos]

		if strings.HasPrefix(arg, "-") {
			if prevFCmd.command.flags == nil {
				cmdErrors = append(cmdErrors, fmt.Errorf("pos [%d]: unknown flag: %s", argPos+1, arg))
			} else {
				prevFCmd.foundFlagIds = append(prevFCmd.foundFlagIds, arg)
			}
			continue
		}
		if len(prevFCmd.foundFlagIds) > 0 && prevFCmd.command.flags != nil {
			err := prevFCmd.command.flags.Parse(prevFCmd.foundFlagIds)
			if err != nil {
				cmdErrors = append(cmdErrors, err)
			}
		}

		cmd, ok := commandMap[arg]
		if !ok {
			cmdErrors = append(cmdErrors, fmt.Errorf("pos [%d]: unknown command: %s", argPos+1, arg))
			continue
		}
		if !slices.Contains(prevFCmd.command.commands, cmd) {
			cmdErrors = append(cmdErrors, fmt.Errorf("pos [%d]: invalid sub command: %s for command: %s", argPos+1, arg, prevFCmd.foundId))
			continue
		}
		if cmd.isActive {
			cmdErrors = append(cmdErrors, fmt.Errorf("pos [%d]: duplicate command: %s", argPos+1, arg))
			continue
		}

		cmd.isActive = true
		fCmds = append(fCmds, &foundCmd{foundId: arg, command: cmd})
		cmdPos++
	}

	prevFCmd := fCmds[cmdPos]
	if len(prevFCmd.foundFlagIds) > 0 && prevFCmd.command.flags != nil {
		err := prevFCmd.command.flags.Parse(prevFCmd.foundFlagIds)
		if err != nil {
			cmdErrors = append(cmdErrors, err)
		}
	}

	if len(cmdErrors) > 0 {
		return errors.Join(cmdErrors...)
	}
	return a.execute(fCmds, args)
}

func (a *Argue) execute(fCmds []*foundCmd, args []string) error {

	cmdErrors := []error{}
	for _, fCmd := range fCmds {

		fCmd.command.isProcessed = true
		if fCmd.command.Run == nil {
			continue
		}

		err := fCmd.command.Run(args)
		fCmd.command.isRun = true
		if err != nil {
			if a.KillOnExecError {
				return err
			}
			cmdErrors = append(cmdErrors, fmt.Errorf("command failed: %w", err))
		}
	}

	if len(cmdErrors) > 0 {
		return errors.Join(cmdErrors...)
	}
	return nil
}
