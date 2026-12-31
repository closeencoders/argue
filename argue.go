package argue

import (
	"fmt"
	"os"
	"sync"
)

// Primary control for command tree execution and error handling.
type Argue struct {

	// Will attempt to run all commands asynchronously. Disabled by default.
	AllAsync bool

	// Executed before any commands run, but after commands and flags are parsed. Disabled by default.
	PreRun func(args []string) error

	// When commands or flags are entered in a manner they cannot be parsed or executed, print the tree to show available commands. Disabled by default.
	HelpOnError bool

	// Creates a default help command at root level. If you add a help command manually, it will override the generated command. Disabled by default.
	// TODO: optional generated help commands for all nested flags
	DefaultHelpCmd bool

	// Creates a default help flag at root level. If you add a help flag manually, it will override the generated flag. Disabled by default.
	// TODO: optional generated help flags for all nested flags
	DefaultHelpFlag bool
}

func (a *Argue) Run(rootCmd *Command) error {
	return a.RunWithArgs(rootCmd, os.Args[1:])
}

func (a *Argue) RunWithArgs(rootCmd *Command, args []string) error {
	if rootCmd == nil {
		return fmt.Errorf("root command was nil")
	}

	if a.DefaultHelpCmd && rootCmd.FindSubCmdByName("help") == nil {
		rootCmd.Add(&Command{
			Names: []string{"h", "help"},
			Run:   func(args []string) error { return rootCmd.PrintTree() },
		})
	}
	var defHelpFlag bool
	if a.DefaultHelpFlag && !rootCmd.hasSubFlagByName("-help", "-h") {
		rootCmd.Flags().AddFlagVar(&defHelpFlag, false, "help", "h", "help with commands usage")
	}

	p := newParser(rootCmd, newTokenizer(rootCmd, args))
	program := p.parseArguments()

	if len(p.errs.Unwrap()) > 0 {
		if a.HelpOnError {
			rootCmd.PrintTree()
		}
		return p.errs
	}

	if defHelpFlag {
		rootCmd.PrintTree()
	}

	if err := a.execute(program, args); err != nil {
		return err
	}

	return nil
}

func (a *Argue) execute(program arguments, args []string) errorHandler {

	errs := &argErrorHandler{}

	if a.PreRun != nil {
		if err := a.PreRun(args); err != nil {
			return errs.add(fmt.Errorf("prerun failed: %v", err))
		}
	}

	var wg sync.WaitGroup
	ch := make(chan error)

	for _, argument := range program {
		if argument.command.Async {
			wg.Add(1)
			go asyncRun(argument, args, ch, &wg)
			continue
		}

		if err := argument.execute(args); err != nil {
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
