package argue

import (
	"flag"
	"io"
)

type Command struct {
	CommandIds []string
	commands   []*Command

	Run func(args []string) error

	flags *flag.FlagSet

	isProcessed bool
	isActive    bool
	isRun       bool
}

type foundCmd struct {
	foundId      string
	foundFlagIds []string
	command      *Command
}

var commandMap map[string]*Command

func (c *Command) AddCommand(commands ...*Command) {
	if commandMap == nil {
		commandMap = make(map[string]*Command)
	}
	for _, command := range commands {
		if len(command.CommandIds) == 0 {
			panic("command must have ids to be invoked")
		}
		c.commands = append(c.commands, command)
		for _, cid := range command.CommandIds {
			commandMap[cid] = command
		}
	}
}

func (c *Command) AddFlag[T any](value *T, long string, defValue T, short string, usage string) {

	if c.flags == nil {
		flagSetName := "root"
		if len(c.CommandIds) > 0 {
			flagSetName = c.CommandIds[0]
		}
		c.flags = flag.NewFlagSet(flagSetName, flag.ContinueOnError)
		c.flags.SetOutput(io.Discard)
	}

	switch v := any(value).(type) {
	case *string:
		def := any(defValue).(string)
		c.flags.StringVar(v, long, def, usage)
		c.flags.StringVar(v, short, def, usage)

	case *bool:
		def := any(defValue).(bool)
		c.flags.BoolVar(v, long, def, usage)
		c.flags.BoolVar(v, short, def, usage)

	case *int:
		def := any(defValue).(int)
		c.flags.IntVar(v, long, def, usage)
		c.flags.IntVar(v, short, def, usage)

	default:
		// TODO:
		panic("invalid flag")
	}
}
