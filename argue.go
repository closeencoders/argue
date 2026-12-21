package argue

import (
	"fmt"
	"os"
	"slices"
	"strings"
	"sync"
)

type Argue struct {
	KillOnInvalidCmd bool
	KillOnExecError  bool
	AllAsync         bool
}

type parsedCmd struct {
	id      string
	flagIds []string
	command *Command
}

func (a *Argue) Run(rootCmd *Command) errorHandler {
	return a.RunWithArgs(rootCmd, os.Args[1:])
}

func (a *Argue) RunWithArgs(rootCmd *Command, args []string) errorHandler {

	errs := &argErrorHandler{}

	if rootCmd == nil {
		return errs.addErr(fmt.Errorf("empty commands"))
	}

	parsedCmds, err := a.parse(rootCmd, args)
	if err != nil {
		return err
	}

	if err := a.execute(parsedCmds, args); err != nil {
		return err
	}

	return nil
}

func (a *Argue) parse(rootCmd *Command, args []string) ([]*parsedCmd, errorHandler) {

	errs := &argErrorHandler{}
	activeMap := make(map[*Command]*Command)
	parsedCmds := []*parsedCmd{{id: "root", command: rootCmd}}

	for argPos, arg := range args {

		if a.KillOnInvalidCmd && len(errs.Unwrap()) > 0 {
			return nil, errs
		}

		prev := parsedCmds[len(parsedCmds)-1]

		if strings.HasPrefix(arg, "-") {
			if !prev.command.hasFlags() {
				errs.addErr(&parseError{arg, argPos, "unknown flag"})
			} else {
				// TODO: account for spaces (--port 8080  vs.  --port=8080  vs.  --port = 8080)
				// TODO: account for combined shorthand flags (-a -v -s  vs.  -avs)
				prev.flagIds = append(prev.flagIds, arg)
			}
			continue
		}

		if err := a.parseFlags(prev); err != nil {
			errs.addErr(err)
		}

		cmd, ok := commandMap[arg]
		if !ok {
			parsedCmds = append(parsedCmds, &parsedCmd{id: arg, command: &Command{}})
			errs.addErr(&parseError{arg, argPos, "unknown command"})
			continue
		}
		parsedCmds = append(parsedCmds, &parsedCmd{id: arg, command: cmd})

		if !slices.Contains(prev.command.commands, cmd) {
			errs.addErr(&parseError{arg, argPos, "invalid command"})
			continue
		}
		if _, ok := activeMap[cmd]; ok {
			errs.addErr(&parseError{arg, argPos, "duplicate command"})
			continue
		}

		activeMap[cmd] = cmd
	}

	prev := parsedCmds[len(parsedCmds)-1]
	if err := a.parseFlags(prev); err != nil {
		errs.addErr(err)
	}

	if len(errs.Unwrap()) > 0 {
		return nil, errs
	}
	return parsedCmds, nil
}

func (a *Argue) parseFlags(cmd *parsedCmd) error {
	if len(cmd.flagIds) > 0 || cmd.command.hasFlags() {
		if err := cmd.command.ParseFlags(cmd.flagIds); err != nil {
			return err
		}
	}
	return nil
}

func (a *Argue) execute(fCmds []*parsedCmd, args []string) errorHandler {

	errs := &argErrorHandler{}

	var wg sync.WaitGroup
	ch := make(chan error)

	for _, fCmd := range fCmds {
		if fCmd.command.Run == nil {
			continue
		}

		if fCmd.command.IsAsync || a.AllAsync {
			wg.Add(1)
			go asyncRun(fCmd, args, ch, &wg)
			continue
		}

		err := fCmd.command.Run(args)
		if err != nil {
			errs.addErr(fmt.Errorf("command failed: %w", err))
			if a.KillOnExecError {
				break
			}
		}
	}

	go func() {
		wg.Wait()
		close(ch)
	}()

	for err := range ch {
		if err != nil {
			errs.addErr(fmt.Errorf("async command failed: %w", err))
		}
	}

	if len(errs.Unwrap()) > 0 {
		return errs
	}
	return nil
}

func asyncRun(fCmd *parsedCmd, args []string, ch chan<- error, wg *sync.WaitGroup) {
	defer wg.Done()
	ch <- fCmd.command.Run(args)
}
