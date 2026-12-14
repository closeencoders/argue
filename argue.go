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

	foundCmds, err := a.parse(rootCmd, args)
	if err != nil {
		return err
	}
	if err := a.execute(foundCmds, args); err != nil {
		return err
	}
	if a.PostRun != nil {
		return a.PostRun(args)
	}
	return nil
}

func (a *Argue) parse(rootCmd *Command, args []string) ([]*foundCmd, error) {

	foundCmds := make([]*foundCmd, 0, len(args)+1)
	rootCmd.isActive = true
	foundCmds = append(foundCmds, &foundCmd{foundId: "root", command: rootCmd})

	cmdPos := 0
	for argPos, arg := range args {

		if a.KillOnInvalidCmd && len(a.cmdErrors) > 0 {
			break
		}

		prevFoundCmd := foundCmds[cmdPos]

		if strings.HasPrefix(arg, "-") {
			if prevFoundCmd.command.flags == nil {
				a.cmdErrors = append(a.cmdErrors, fmt.Errorf("pos [%d]: unknown flag: %s", argPos+1, arg))
			} else {
				prevFoundCmd.foundFlagIds = append(prevFoundCmd.foundFlagIds, arg)
			}
			continue
		}

		a.parseFlags(prevFoundCmd)

		cmd, ok := commandMap[arg]
		if !ok {
			a.cmdErrors = append(a.cmdErrors, fmt.Errorf("pos [%d]: unknown command: %s", argPos+1, arg))
			continue
		}
		if !slices.Contains(prevFoundCmd.command.commands, cmd) {
			a.cmdErrors = append(a.cmdErrors, fmt.Errorf("pos [%d]: invalid sub command: %s for command: %s", argPos+1, arg, prevFoundCmd.foundId))
			continue
		}
		if cmd.isActive {
			a.cmdErrors = append(a.cmdErrors, fmt.Errorf("pos [%d]: duplicate command: %s", argPos+1, arg))
			continue
		}

		cmd.isActive = true
		foundCmds = append(foundCmds, &foundCmd{foundId: arg, command: cmd})
		cmdPos++
	}

	prevFCmd := foundCmds[cmdPos]
	a.parseFlags(prevFCmd)

	if len(a.cmdErrors) > 0 {
		return nil, a.getErrors()
	}
	return foundCmds, nil
}

func (a *Argue) parseFlags(foundCmd *foundCmd) {
	if len(foundCmd.foundFlagIds) == 0 || foundCmd.command.flags == nil {
		return
	}
	if err := foundCmd.command.flags.Parse(foundCmd.foundFlagIds); err != nil {
		a.cmdErrors = append(a.cmdErrors, err)
	}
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
			a.cmdErrors = append(a.cmdErrors, fmt.Errorf("command failed: %w", err))
			if a.KillOnExecError {
				break
			}
		}
	}

	if len(a.cmdErrors) > 0 {
		return a.getErrors()
	}
	return nil
}

func (a *Argue) getErrors() error {
	err := errors.Join(a.cmdErrors...)
	clear(a.cmdErrors)
	return err
}
