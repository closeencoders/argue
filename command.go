package argue

import (
	"flag"
	"fmt"
	"go/token"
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

func (c *Command) Add(cmds ...*Command) {
	if err := c.registerCmds(cmds...); err != nil {
		panic(err.Error())
	}
}

func (c *Command) registerCmds(cmds ...*Command) error {
	errs := &argErrorHandler{}
	if c.commands == nil {
		c.commands = make(map[string]*Command)
	}
	for _, cmd := range cmds {
		if err := c.registerCmd(cmd); err != nil {
			errs.add(err)
		}
	}
	return errs.collapse()
}

func (c *Command) registerCmd(cmd *Command) error {
	if cmd == nil {
		return fmt.Errorf("cannot register nil command to parent: %s", c.Names)
	}
	if c == cmd {
		return fmt.Errorf("cannot register command to itself: %s", c.Names)
	}
	for _, name := range cmd.Names {
		name = strings.TrimSpace(name)
		if err := validateArgName(name); err != nil {
			return err
		}
		if c.commands[name] != nil {
			return fmt.Errorf("duplicate command name cannot be registered at the same level in command tree: %s, parent: %s", name, c.Names)
		}
		c.commands[name] = cmd
	}
	return nil
}

// TODO: I am allowing the usage of misc character for now. Not sure what restrictions make sense yet.
func validateArgName(name ...string) error {
	for _, n := range name {
		if strings.TrimSpace(n) == "" {
			return fmt.Errorf("empty name: %s", n)
		}
		if token.IsKeyword(n) || n == "true" || n == "false" || n == "nil" {
			return fmt.Errorf("cannot use keyword or reserved name as an id: %s", name)
		}
	}
	return nil
}

func (c *Command) findSubCmd(name string) *Command {
	if c.commands == nil {
		return nil
	}
	return c.commands[name]
}

func (c *Command) findCmdByName(name string) *Command {
	if cmd := c.commands[name]; cmd != nil {
		return cmd
	}
	for _, child := range c.commands {
		if found := child.findCmdByName(name); found != nil {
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

// Add a basic flag and return a pointer to its value. The default value's type determines the flag's type.
func (a *argueFlag) AddFlag[T flagType](long string, defValue T, short string, usage string) *T {
	var value T
	a.AddFlagVar(&value, long, defValue, short, usage)
	return &value
}

// Add a basic flag by assigning a pointer to the generated flag value. The provided type determines the flag’s type.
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
		panic("invalid flag type")
	}
	return a
}

func registerFlag[T any](value *T, long string, def any, short string, use string, register func(*T, string, T, string)) {

	long = strings.TrimSpace(long)
	short = strings.TrimSpace(short)
	use = strings.TrimSpace(use)

	if err := validateArgName(long, short); err != nil {
		panic("cannot register flag: " + err.Error())
	}

	d, ok := def.(T)
	if !ok {
		panic("default flag value type doesn't match")
	}
	register(value, long, d, use)
	register(value, short, d, use)
}
