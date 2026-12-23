package argue

import (
	"fmt"
	"os"
	"sync"
)

type Argue struct {
	KillOnInvalidCmd bool
	KillOnExecError  bool
	AllAsync         bool
}

func (a *Argue) Run(rootCmd *Command) errorHandler {
	return a.RunWithArgs(rootCmd, os.Args[1:])
}

func (a *Argue) RunWithArgs(rootCmd *Command, args []string) errorHandler {

	errs := &argErrorHandler{}

	if rootCmd == nil {
		return errs.addErr(fmt.Errorf("empty commands"))
	}

	p := newParser(rootCmd, newTokenizer(args))

	program := p.ParseProgram()

	if len(p.errors.Unwrap()) > 0 {
		return &p.errors
	}

	if err := a.execute(program, args); err != nil {
		return err
	}

	return nil
}

func (a *Argue) execute(fCmds program, args []string) errorHandler {

	errs := &argErrorHandler{}

	var wg sync.WaitGroup
	ch := make(chan error)

	for _, fCmd := range fCmds {

		// if fCmd.cmd.IsAsync {
		// 	asyncRun(fCmd, args, ch, &wg)
		// }

		err := fCmd.execute(args)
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

func asyncRun(fCmd *argument, args []string, ch chan<- error, wg *sync.WaitGroup) {
	defer wg.Done()
	ch <- fCmd.execute(args)
}
