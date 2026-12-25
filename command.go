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
	if c.argueFlags == nil || c.argueFlags.flags == nil {
		return fmt.Errorf("no flags defined for parsing")
	}
	return c.argueFlags.flags.Parse(flags)
}

func (a *argueFlag) AddFlag[T any](long string, defValue T, short string, usage string) *T {
	var value T
	a.AddFlagVar(&value, long, defValue, short, usage)
	return &value
}

func (a *argueFlag) AddFlagVar[T any](value *T, long string, defValue T, short string, usage string) *argueFlag {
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
