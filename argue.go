package argue

import (
	"errors"
	"flag"
	"fmt"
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

	FlagSet *flag.FlagSet

	Run func(args []string) error

	isActive    bool
	isProcessed bool
}
type Flag struct {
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
		c.commands = append(c.commands, command)
		for _, cid := range command.CommandIds {
			commandMap[cid] = command
		}
	}
}

func (a *Argue) Run(rootCmd *Command) error {
	return a.RunWithArgs(rootCmd, os.Args[1:])
}

func (a *Argue) RunWithArgs(rootCmd *Command, args []string) error {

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

		if strings.Contains(arg, "#") || arg == "-" || arg == "--" {
			cmdErrors = append(cmdErrors, fmt.Errorf("pos [%d]: invalid argument [%s]", argPos+1, arg))
			continue
		}

		prevFCmd := fCmds[cmdPos]

		if strings.HasPrefix(arg, "-") {
			prevFCmd.foundFlagIds = append(prevFCmd.foundFlagIds, arg)
			continue
		}
		if len(prevFCmd.foundFlagIds) > 0 {
			err := prevFCmd.command.FlagSet.Parse(prevFCmd.foundFlagIds)
			if err != nil {
				cmdErrors = append(cmdErrors, err)
			}
		}

		cmd, ok := commandMap[arg]
		if !ok {
			cmdErrors = append(cmdErrors, fmt.Errorf("pos [%d]: unknown command [%s]", argPos+1, arg))
			continue
		}
		if !slices.Contains(prevFCmd.command.commands, cmd) {
			cmdErrors = append(cmdErrors, fmt.Errorf("pos [%d]: invalid sub command [%s] for command [%s]", argPos+1, arg, prevFCmd.foundId))
			continue
		}
		if cmd.isActive {
			cmdErrors = append(cmdErrors, fmt.Errorf("pos [%d]: duplicate command [%s]", argPos+1, arg))
			continue
		}

		cmd.isActive = true
		fCmds = append(fCmds, &foundCmd{foundId: arg, command: cmd})
		cmdPos++
	}

	prevFCmd := fCmds[cmdPos]
	if len(prevFCmd.foundFlagIds) > 0 {
		err := prevFCmd.command.FlagSet.Parse(prevFCmd.foundFlagIds)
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
		if fCmd.command.Run != nil {
			if err := fCmd.command.Run(args); err != nil {
				if a.KillOnExecError {
					return err
				}
				cmdErrors = append(cmdErrors, fmt.Errorf("command failed: %w", err))
			}
		}
		fCmd.command.isProcessed = true
	}

	if len(cmdErrors) > 0 {
		return errors.Join(cmdErrors...)
	}
	return nil
}
