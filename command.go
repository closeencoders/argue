package argue

import (
	"flag"
	"fmt"
	"io"
	"strings"
)

type Command struct {
	Names   []string
	Run     func(args []string) error
	IsAsync bool

	commands   map[string]*Command
	argueFlags *argueFlag
}

type argueFlag struct {
	flags *flag.FlagSet
}

func (af *argueFlag) Parse(args []string) error {
	return af.flags.Parse(args)
}

func (ct *Command) Add(cmds ...*Command) {
	if err := ct.registerCmds(cmds...); err != nil {
		panic(err.Error())
	}
}

func (ct *Command) registerCmds(cmds ...*Command) error {
	if ct.commands == nil {
		ct.commands = make(map[string]*Command)
	}
	errs := &argErrorHandler{}
	for _, cmd := range cmds {
		if len(cmd.Names) == 0 {
			errs.add(fmt.Errorf("cannot register command without names to parent: %s without a name", ct.Names))
			continue
		}

		if ct == cmd {
			panic(fmt.Errorf("cannot register command to itself"))
		}

		for _, name := range cmd.Names {
			if strings.TrimSpace(name) == "" {
				errs.add(fmt.Errorf("cannot register command with an empty name: %s to parent: %s", cmd.Names, ct.Names))
				continue
			}

			if ct.commands[name] != nil {
				errs.add(fmt.Errorf("duplicate command name cannot be registered at the same level in command tree: %s, parent: %s", name, ct.Names))
			} else {
				ct.commands[name] = cmd
			}
		}
	}
	return errs.collapse()
}

func (c *Command) findSubCmd(name string) *Command {
	if c.commands == nil {
		return nil
	}
	return c.commands[name]
}

func (c *Command) findCmd(name string) *Command {
	if cmd := c.commands[name]; cmd != nil {
		return cmd
	}
	for _, child := range c.commands {
		if found := child.findCmd(name); found != nil {
			return found
		}
	}
	return nil
}

func (c *Command) Flags() *argueFlag {

	if c.argueFlags != nil {
		return c.argueFlags
	}

	flagSetName := "unknown"
	if len(c.Names) > 0 {
		flagSetName = c.Names[0]
	}
	fs := flag.NewFlagSet(flagSetName, flag.ContinueOnError)
	fs.SetOutput(io.Discard)

	c.argueFlags = &argueFlag{fs}
	return c.argueFlags
}

type flagType interface {
	string | bool | int | int64
}

func (a *argueFlag) AddFlag[T flagType](long string, defValue T, short string, usage string) *T {
	var value T
	a.AddFlagVar(&value, long, defValue, short, usage)
	return &value
}

func (a *argueFlag) AddFlagVar[T flagType](value *T, long string, def T, short string, use string) *argueFlag {
	switch v := any(value).(type) {
	case *string:
		registerFlag(v, long, def, short, use, a.flags.StringVar)
	case *bool:
		registerFlag(v, long, def, short, use, a.flags.BoolVar)
	case *int:
		registerFlag(v, long, def, short, use, a.flags.IntVar)
	case *int64:
		registerFlag(v, long, def, short, use, a.flags.Int64Var)
	default:
		panic("invalid flag")
	}
	return a
}

func registerFlag[T any](value *T, long string, def any, short string, use string, register func(*T, string, T, string)) {
	d, ok := def.(T)
	if !ok {
		panic("default flag value type doesn't match")
	}
	register(value, long, d, use)
	register(value, short, d, use)
}
