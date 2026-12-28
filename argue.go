package argue

import (
	"fmt"
	"os"
	"sync"
)

type Argue struct {
	// Will attempt to force all commands to run asynchronously.
	AllAsync bool
	// Executed before any commands run, but after commands and flags are parsed.
	PreRun func(args []string) error
}

func (a *Argue) Run(rootCmd *Command) error {
	return a.RunWithArgs(rootCmd, os.Args[1:])
}

func (a *Argue) RunWithArgs(rootCmd *Command, args []string) error {

	p := newParser(rootCmd, newTokenizer(rootCmd, args))
	program := p.parseArguments()

	if len(p.errs.Unwrap()) > 0 {
		return p.errs
	}
	if err := a.execute(program, args); err != nil {
		return err
	}

	return nil
}

func (a *Argue) execute(fCmds arguments, args []string) errorHandler {

	errs := &argErrorHandler{}

	if a.PreRun != nil {
		if err := a.PreRun(args); err != nil {
			return errs.add(fmt.Errorf("prerun failed: %v", err))
		}
	}

	var wg sync.WaitGroup
	ch := make(chan error)

	for _, fCmd := range fCmds {
		if fCmd.command.IsAsync {
			wg.Add(1)
			go asyncRun(fCmd, args, ch, &wg)
			continue
		}

		if err := fCmd.execute(args); err != nil {
			errs.add(fmt.Errorf("command failed: %w", err))
			break
		}
	}
	go func() {
		wg.Wait()
		close(ch)
	}()

	for err := range ch {
		if err != nil {
			errs.add(fmt.Errorf("async command failed: %w", err))
		}
	}
	return errs.collapse()
}

func asyncRun(fCmd *argument, args []string, ch chan<- error, wg *sync.WaitGroup) {
	defer wg.Done()
	ch <- fCmd.execute(args)
}
