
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
    </tbody>
</table>

# Argue
CLI arguments learning project. This code is not fully released and is subject to change.

## Example
```Go

// The root command acts as the base application for pre-processing and misc flags
// The system will not check if you entered the root command and will be set to active.
// e.g.  yourapp -flag -flag ... command -flag -flag ... subcommand -flag -flag ....
root := Command{}

test := true

cmd1 := argue.Command{
    CommandIds: []string{"cmd1"},
    Run: func(args []string) error {
        fmt.Printf("Running CMD1")
        return nil
    },
}
cmd1.AddFlag(&test, "test", false, "t", "testing")

cmd2 := argue.Command{
    CommandIds: []string{"cmd2"},
    Run: func(args []string) error {
        fmt.Printf("Running CMD2")
        return nil
    },
}

/*
 * root
 *  \__cmd1
 *      \__cmd2
 */
cmd1.AddCommand(&cmd2)
root.AddCommand(&cmd1)

ar := argue.Argue{}

err := ar.Run(&root)
```
