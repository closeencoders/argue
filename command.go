package argue

import (
	"flag"
	"fmt"
	"io"
)

type Command struct {
	CommandIds []string
	subCmds    []*Command

	Run func(args []string) error

	argueFlags *argueFlag

	IsAsync bool
}

type argueFlag struct {
	flags *flag.FlagSet
}

var commandMap map[string]*Command

func getCmd(name string) *Command {
	return commandMap[name]
}

func (c *Command) AddCmd(commands ...*Command) {

	if commandMap == nil {
		commandMap = make(map[string]*Command)
	}

	for _, command := range commands {
		if len(command.CommandIds) == 0 {
			panic("command must have ids to be invoked")
		}
		c.subCmds = append(c.subCmds, command)
		for _, cid := range command.CommandIds {
			commandMap[cid] = command
		}
	}
}

func (a *argueFlag) BoolVar(v *bool, long string, def bool, short string, usage string) *argueFlag {
	a.flags.BoolVar(v, long, def, usage)
	a.flags.BoolVar(v, short, def, usage)
	return a
}

func (a *argueFlag) Bool(long string, def bool, short string, usage string) *bool {
	var b bool
	a.BoolVar(&b, long, def, short, usage)
	return &b
}

func (a *argueFlag) StringVar(v *string, long string, def string, short string, usage string) *argueFlag {
	a.flags.StringVar(v, long, def, usage)
	a.flags.StringVar(v, short, def, usage)
	return a
}

func (a *argueFlag) String(long string, def string, short string, usage string) *string {
	var s string
	a.StringVar(&s, long, def, short, usage)
	return &s
}

func (a *argueFlag) IntVar(v *int, long string, def int, short string, usage string) *argueFlag {
	a.flags.IntVar(v, long, def, usage)
	a.flags.IntVar(v, short, def, usage)
	return a
}

func (a *argueFlag) Int(long string, def int, short string, usage string) *int {
	var i int
	a.IntVar(&i, long, def, short, usage)
	return &i
}

func (c *Command) Flags() *argueFlag {

	if c.argueFlags != nil {
		return c.argueFlags
	}

	flagSetName := "root"
	if len(c.CommandIds) > 0 {
		flagSetName = c.CommandIds[0]
	}

	// TODO: how to expose these options and direct it into the same steam properly
	fs := flag.NewFlagSet(flagSetName, flag.ContinueOnError)
	fs.SetOutput(io.Discard)

	c.argueFlags = &argueFlag{fs}
	return c.argueFlags
}

func (c *Command) parseFlags(flags []string) error {
	if !c.hasFlags() {
		return fmt.Errorf("no flags defined for parsing")
	}
	return c.argueFlags.flags.Parse(flags)
}

func (c *Command) hasFlags() bool {
	return c.argueFlags != nil && c.argueFlags.flags != nil
}

// Experimenting with generics, I'm doubt I will keep this
func (a *argueFlag) AddFlag[T any](value *T, long string, defValue T, short string, usage string) *argueFlag {
	switch v := any(value).(type) {
	case *string:
		def := any(defValue).(string)
		a.flags.StringVar(v, long, def, usage)
		a.flags.StringVar(v, short, def, usage)

	case *bool:
		def := any(defValue).(bool)
		a.flags.BoolVar(v, long, def, usage)
		a.flags.BoolVar(v, short, def, usage)

	case *int:
		def := any(defValue).(int)
		a.flags.IntVar(v, long, def, usage)
		a.flags.IntVar(v, short, def, usage)

	default:
		// TODO:
		panic("invalid flag")
	}

	return a
}
