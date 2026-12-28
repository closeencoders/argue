
<table>
    <thead>
        <tr>
            <th>Branch</th>
            <th>Go Version</th>
            <th>Status</th>
            <th>Coverage</th>
        </tr>
    </thead>
    <tbody>
        <tr>
            <td><a href="https://github.com/closeencoders/argue/tree/main">main</a></td>
            <td><a href="https://github.com/closeencoders/argue/blob/main/go.mod"><img src="https://img.shields.io/github/go-mod/go-version/closeencoders/argue.svg" alt="Main Go Version"></a></td>
            <td><a href="https://github.com/closeencoders/argue/actions/workflows/go.yml?query=branch%3Amain"><img src="https://github.com/closeencoders/argue/actions/workflows/go.yml/badge.svg?branch=main" alt="Main Status"></a></td>
            <td><a href="https://github.com/closeencoders/argue/actions"><img src="https://raw.githubusercontent.com/closeencoders/argue/badges/.badges/main/coverage.svg?branch=main" alt="Main Coverage"></a></td>
        </tr>
		<tr>
            <td><a href="https://github.com/closeencoders/argue/tree/dev">dev</a></td>
            <td><a href="https://github.com/closeencoders/argue/blob/dev/go.mod"><img src="https://img.shields.io/github/go-mod/go-version/closeencoders/argue.svg" alt="Dev Go Version"></a></td>
            <td><a href="https://github.com/closeencoders/argue/actions/workflows/go.yml?query=branch%3Adev"><img src="https://github.com/closeencoders/argue/actions/workflows/go.yml/badge.svg?branch=dev" alt="Dev Status"></a></td>
            <td><a href="https://github.com/closeencoders/argue/actions"><img src="https://raw.githubusercontent.com/closeencoders/argue/badges/.badges/dev/coverage.svg?branch=dev" alt="Dev Coverage"></a></td>
        </tr>
    </tbody>
</table>

# Argue

Argue is a **learning** project for building command-line interfaces with nested commands and flags. The project is still under development, so its API and behavior and documentation is subject to change.

## Example

The root command provides the base behavior for preprocessing and miscellaneous flags. It is activated automatically, users do not need to enter a root command explicitly.

For example, the usage of a tool could contain root-level flags, followed by a command and its flags, then a subcommand and its flags. Internally, Go's standard library flags will set the provided pointer to the desired value.

```text
myapp -flag -flag command -flag -flag subcommand -flag -flag
```

## Example

This example creates this command tree:

```text
root [-rf, -rootflag]
└── cmd1 [-t, -test]
    └── cmd2
```


```Go
package main

import (
	"fmt"

	"github.com/closeencoders/argue"
)

func main() {
	root := argue.Command{}

	test := true

	epicRootFlag := root.Flags().AddFlag("rootflag", 300, "rf", "test root flag")

	cmd1 := argue.Command{
		Names: []string{"cmd1"},
		Run: func(args []string) error {
			fmt.Println("Running CMD1")
			return nil
		},
	}
	cmd1.Flags().AddFlagVar(&test, "test", false, "t", "testing")

	cmd2 := argue.Command{
		Names: []string{"cmd2"},
		Run: func(args []string) error {
			fmt.Println("Running CMD2")
			return nil
		},
	}

	cmd1.Add(&cmd2)
	root.Add(&cmd1)

	fmt.Println("Before: ")
	fmt.Println("> cmd flag: ", test)
	fmt.Println("> root flag: ", *epicRootFlag)

	ar := argue.Argue{
		PreRun: func(args []string) error {
			fmt.Println("Runs before any command execution, but just after command and flag parsing.")
			return nil
		},
		AllAsync: false,
	}

	if err := ar.Run(&root); err != nil {
		fmt.Println(err)
	}

	fmt.Println("After: ")
	fmt.Println("> cmd flag: ", test)
	fmt.Println("> root flag: ", *epicRootFlag)
}
```

Then an example run from a terminal may look like:

```shell
yourapp cmd1 -t cmd2

```

```shell
yourapp -rf 400 cmd1 -t true cmd2
yourapp -rf=400 cmd1 -t=true cmd2
yourapp -rf = 400 cmd1 -t = true cmd2
```

If not compiled, use standard `go run <loc>`:

```shell
go run . -rf 400 cmd1 -t true cmd2
```

Not yet supported:

```shell
-flag= xxx or -flag =xxx
```

Note: be aware, for boolean flags, if your shell places special value on (true/false) then use -flag=true/false instead of extra space(s)