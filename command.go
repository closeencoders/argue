package argue

import (
	"flag"
	"fmt"
	"io"
	"slices"
	"strings"
)

// Custom command node for command tree to be executed.
type Command struct {
	// All IDs that can be used to invoke the command. IDs must be unique at the same level in command tree.
	Names []string
	// Describe the command's purpose and usage.
	Usage string
	// The desired behavior on execution of this command.
	Run func(args []string) error
	// Will attempt to run this command asynchronously.
	Async bool

	commands   []*Command
	help       *Command
	argueFlags *argueFlag
}

type flagType interface {
	string | bool | int | int64
}

type argueFlag struct {
	flags *flag.FlagSet
	raw   []flagz
}

// TODO:
type flagz struct {
	names []string
	usage string
}

var reserved = []string{
	"nil", "null", "0",
	"\"", ",", ".", "\\",
	"&&", "||",
	"false", "true",
}

func (af *argueFlag) Parse(args []string) error {
	if af.flags == nil {
		return fmt.Errorf("no flags set to parse")
	}
	return af.flags.Parse(args)
}

func (c *Command) Add(cmds ...*Command) {
	if err := c.registerCmds(cmds...); err != nil {
		panic(err.Error())
	}
}

func (c *Command) registerCmds(cmds ...*Command) error {
	errs := &argErrorHandler{}
	for _, cmd := range cmds {
		if err := c.registerCmd(cmd); err != nil {
			errs.add(err)
		}
	}
	return errs.collapse()
}

func (c *Command) registerCmd(cmd *Command) error {
	switch {
	case cmd == nil:
		return fmt.Errorf("cannot register nil command to parent: %s", c.Names)
	case c == cmd:
		return fmt.Errorf("cannot register command to itself: %s", c.Names)
	case slices.Contains(cmd.commands, c):
		return fmt.Errorf("circular command structure detected, cannot re-register command: %s to parent: %s", cmd.Names, c.Names)
	}

	for _, name := range cmd.Names {
		name = strings.TrimSpace(strings.ToLower(name))
		if err := validateArgName(name); err != nil {
			return err
		}
		if c.FindSubCmdByName(name) != nil {
			return fmt.Errorf("duplicate command at the same level in command tree: %s, parent: %s", name, c.Names)
		}
	}

	c.commands = append(c.commands, cmd)
	return nil
}

// TODO: allowing the usage of misc character for now. Not sure what restrictions make sense yet.
func validateArgName(names ...string) error {
	for _, n := range names {
		switch {
		case n == "":
			return fmt.Errorf("empty name: %s", n)
		case strings.HasPrefix(n, "-"):
			return fmt.Errorf("flags and commands do not need manually defined hyphen prefixes: %s", n)
		case slices.Contains(reserved, n):
			return fmt.Errorf("some keywords or reserved name cannot be used as an id: %s", n)
		}
	}
	return nil
}

// Search only this command's flags until a flag matching a provided name is found. Else return nil.
func (c *Command) hasSubFlagByName(names ...string) bool {
	for _, n := range names {
		for _, flag := range c.Flags().raw {
			if slices.Contains(flag.names, n) {
				return true
			}
		}
	}
	return false
}

// Traverse only this command's leaf commands until a command with provided name is found. Else return nil.
func (c *Command) FindSubCmdByName(name string) *Command {
	for _, cmd := range c.commands {
		if slices.Contains(cmd.Names, name) {
			return cmd
		}
	}
	return nil
}

// Traverse entire command tree until a command with provided name is found. Else return nil.
func (c *Command) FindCmdByName(name string) *Command {
	if cmd := c.FindSubCmdByName(name); cmd != nil {
		return cmd
	}
	for _, child := range c.commands {
		if found := child.FindCmdByName(name); found != nil {
			return found
		}
	}
	return nil
}

// Show current structure of command tree from this command to std out.
// TODO: allow passing in a different buffer or to io writer.
func (c *Command) PrintTree() error {
	var sb strings.Builder
	c.writeTree(&sb, "", true, true, make(map[*Command]bool))
	fmt.Print(sb.String())
	return nil
}

// TODO: need to optimize and refine this
func (c *Command) writeTree(sb *strings.Builder, prefix string, isLast bool, isRoot bool, active map[*Command]bool) {
	name := strings.Join(c.Names, ", ")
	linePrefix := prefix
	if !isRoot {
		branch := "├─"
		if isLast {
			branch = "└─"
		}
		linePrefix += branch
	}

	if active[c] {
		fmt.Fprintf(sb, "%s%s: [cycle]\n", linePrefix, name)
		return
	}

	fmt.Fprintf(sb, "%s[%s]: %s: async: %t\n", linePrefix, name, c.Usage, c.Async)

	active[c] = true
	defer delete(active, c)

	childPrefix := prefix
	if !isRoot {
		if isLast {
			childPrefix += "  "
		} else {
			childPrefix += "│ "
		}
	}

	flags := c.Flags().raw
	totalChildren := len(flags) + len(c.commands)
	childIndex := 0

	for _, f := range flags {
		childIndex++
		branch := "├─>"
		if childIndex == totalChildren {
			branch = "└─>"
		}
		flagNames := strings.Join(f.names, ", ")
		fmt.Fprintf(sb, "%s%s[%s]: %s \n", childPrefix, branch, flagNames, f.usage)
	}

	for _, cmd := range c.commands {
		childIndex++
		if cmd == nil {
			continue
		}
		isLast = childIndex == totalChildren
		cmd.writeTree(sb, childPrefix, isLast, false, active)
	}
}

// Get flags for current command for manipulation.
func (c *Command) Flags() *argueFlag {
	if c.argueFlags != nil {
		return c.argueFlags
	}
	name := "anonymous"
	if len(c.Names) > 0 && c.Names[0] != "" {
		name = c.Names[0] + "-flags"
	}
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	c.argueFlags = &argueFlag{flags: fs}
	return c.argueFlags
}

// Add a flag and return a generated pointer to its value. The type of the default value determines the flag's type.
func (a *argueFlag) AddFlag[T flagType](def T, long string, short string, use string) *T {
	var value T
	a.AddFlagVar(&value, def, long, short, use)
	return &value
}

// Add a flag to a command and assign the given pointer to access its value. The provided value and default type determines the flag's type.
func (a *argueFlag) AddFlagVar[T flagType](value *T, def T, long string, short string, use string) *argueFlag {
	switch v := any(value).(type) {
	case *string:
		a.registerFlag(v, long, def, short, use, a.flags.StringVar)
	case *bool:
		a.registerFlag(v, long, def, short, use, a.flags.BoolVar)
	case *int:
		a.registerFlag(v, long, def, short, use, a.flags.IntVar)
	case *int64:
		a.registerFlag(v, long, def, short, use, a.flags.Int64Var)
	default:
		panic("invalid flag type")
	}
	return a
}

func (a *argueFlag) registerFlag[T any](value *T, long string, def any, short string, use string, register func(*T, string, T, string)) {

	long = strings.TrimSpace(strings.ToLower(long))
	short = strings.TrimSpace(strings.ToLower(short))
	use = strings.TrimSpace(use)

	a.raw = append(a.raw, flagz{names: []string{"-" + short, "-" + long}, usage: use})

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
