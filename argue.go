package argue

import (
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
	"sync"
)

type Argue struct {
	KillOnInvalidCmd bool
	KillOnExecError  bool

	PostRun func(args []string) error

	cmdErrors []error

	allAsync bool
}

type foundCmd struct {
	foundId      string
	foundFlagIds []string
	command      *Command
}

type argError struct {
	arg string
	pos int
	msg string
}

func (e argError) Error() string {
	return fmt.Sprintf("pos %d: %s: %s", e.pos, e.msg, e.arg)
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

	rootCmd.isActive = true
	foundCmds := []*foundCmd{{foundId: "root", command: rootCmd}}
	cmdPos := 0
	for argPos, arg := range args {
		if a.KillOnInvalidCmd && len(a.cmdErrors) > 0 {
			break
		}

		prevFoundCmd := foundCmds[cmdPos]

		if strings.HasPrefix(arg, "-") {
			if prevFoundCmd.command.flags == nil {
				a.addErr(argError{arg, argPos + 1, "unknown flag"})
			} else {
				prevFoundCmd.foundFlagIds = append(prevFoundCmd.foundFlagIds, arg)
			}
			continue
		}
		a.parseFlags(prevFoundCmd)

		cmd, ok := commandMap[arg]
		cmdPos++

		// TODO: I might just put the errors inside the found commands, name it something else, and treat them like tokens. Not sure.
		if !ok {
			foundCmds = append(foundCmds, &foundCmd{foundId: arg, command: &Command{}})
			a.addErr(argError{arg, argPos + 1, "unknown command"})
			continue
		}
		foundCmds = append(foundCmds, &foundCmd{foundId: arg, command: cmd})

		if !slices.Contains(prevFoundCmd.command.commands, cmd) {
			a.addErr(argError{arg, argPos + 1, "invalid command"})
			continue
		}
		if cmd.isActive {
			a.addErr(argError{arg, argPos + 1, "duplicate command"})
			continue
		}

		cmd.isActive = true
	}
	a.parseFlags(foundCmds[cmdPos])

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

	var wg sync.WaitGroup
	ch := make(chan error)

	for _, fCmd := range fCmds {
		fCmd.command.isProcessed = true
		if fCmd.command.Run == nil {
			continue
		}

		var err error
		if fCmd.command.IsAsync || a.allAsync {

			wg.Add(1)
			go asyncRun(fCmd, args, ch, &wg)

		} else {
			err = fCmd.command.Run(args)
			fCmd.command.isRun = true
			if err != nil {
				a.addErr(fmt.Errorf("command failed: %w", err))
				if a.KillOnExecError {
					break
				}
			}
		}
	}

	go func() {
		wg.Wait()
		close(ch)
	}()

	for err := range ch {
		if err != nil {
			a.addErr(err)
		}
	}

	if len(a.cmdErrors) > 0 {
		return a.getErrors()
	}
	return nil
}

func asyncRun(fCmd *foundCmd, args []string, ch chan<- error, wg *sync.WaitGroup) {
	defer wg.Done()
	fCmd.command.isRun = true
	ch <- fCmd.command.Run(args)
}

func (a *Argue) addErr(err error) {
	a.cmdErrors = append(a.cmdErrors, err)
}

func (a *Argue) getErrors() error {
	err := errors.Join(a.cmdErrors...)
	clear(a.cmdErrors)
	return err
}
