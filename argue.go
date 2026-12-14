package argue

import (
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
)

type Argue struct {
	KillOnInvalidCmd bool
	KillOnExecError  bool

	PostRun func(args []string) error

	cmdErrors []error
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
	cmdPos := 0
	for argPos, arg := range args {

		if a.KillOnInvalidCmd && len(a.cmdErrors) > 0 {
			break
		}

		prevFCmd := fCmds[cmdPos]

		if strings.HasPrefix(arg, "-") {
			if prevFCmd.command.flags == nil {
				a.cmdErrors = append(a.cmdErrors, fmt.Errorf("pos [%d]: unknown flag: %s", argPos+1, arg))
			} else {
				prevFCmd.foundFlagIds = append(prevFCmd.foundFlagIds, arg)
			}
			continue
		}
		if len(prevFCmd.foundFlagIds) > 0 && prevFCmd.command.flags != nil {
			err := prevFCmd.command.flags.Parse(prevFCmd.foundFlagIds)
			if err != nil {
				a.cmdErrors = append(a.cmdErrors, err)
			}
		}

		cmd, ok := commandMap[arg]
		if !ok {
			a.cmdErrors = append(a.cmdErrors, fmt.Errorf("pos [%d]: unknown command: %s", argPos+1, arg))
			continue
		}
		if !slices.Contains(prevFCmd.command.commands, cmd) {
			a.cmdErrors = append(a.cmdErrors, fmt.Errorf("pos [%d]: invalid sub command: %s for command: %s", argPos+1, arg, prevFCmd.foundId))
			continue
		}
		if cmd.isActive {
			a.cmdErrors = append(a.cmdErrors, fmt.Errorf("pos [%d]: duplicate command: %s", argPos+1, arg))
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
			a.cmdErrors = append(a.cmdErrors, err)
		}
	}

	if len(a.cmdErrors) > 0 {
		return a.processErrors()
	}
	if err := a.execute(fCmds, args); err != nil {
		return err
	}
	if a.PostRun != nil {
		return a.PostRun(args)
	}

	return nil
}

func (a *Argue) execute(fCmds []*foundCmd, args []string) error {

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
			a.cmdErrors = append(a.cmdErrors, fmt.Errorf("command failed: %w", err))
		}
	}

	if len(a.cmdErrors) > 0 {
		return a.processErrors()
	}
	return nil
}

func (a *Argue) processErrors() error {
	err := errors.Join(a.cmdErrors...)
	clear(a.cmdErrors)
	return err
}
