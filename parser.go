package argue

import (
	"slices"

	"github.com/closeencoders/argue/token"
)

type parser struct {
	rootCmd   *Command
	tokenizer *tokenizer

	curCmd *argument

	curToken  token.Token
	peekToken token.Token

	errors argErrorHandler

	pos int
}

func newParser(rootCmd *Command, tz *tokenizer) *parser {
	p := &parser{
		rootCmd:   rootCmd,
		tokenizer: tz,
	}

	// TODO: Move
	p.curCmd = &argument{Token: token.Token{Literal: "root", Type: token.CMD}}
	p.curCmd.command = rootCmd

	p.nextToken()
	p.nextToken()

	return p
}

type program []*argument

type argument struct {
	Token   token.Token
	Flags   []*argument
	command *Command
}

func (a *argument) execute(args []string) error {
	if a.command != nil && a.command.Run != nil {
		return a.command.Run(args)
	}
	return nil
}

func (a *argument) parseFlags() error {
	if len(a.Flags) == 0 {
		return nil
	}
	flags := []string{}
	for _, f := range a.Flags {
		flags = append(flags, f.Token.Literal)
	}
	return a.command.parseFlags(flags)
}

func (p *parser) nextToken() {
	p.curToken = p.peekToken
	p.peekToken = p.tokenizer.nextToken()
}

func (p *parser) ParseProgram() program {

	program := program{}
	program = append(program, p.curCmd)

	for p.curToken.Type != token.EOF {
		argument := p.parseArgument()
		if argument != nil {
			program = append(program, argument)
		}
	}
	if err := p.curCmd.parseFlags(); err != nil {
		p.errors.addErr(&parseError{arg: p.curToken.Literal, pos: p.pos, msg: "invalid flag"})
	}
	return program
}

func (p *parser) parseArgument() *argument {

	var argu *argument

	switch p.curToken.Type {
	case token.CMD:
		if err := p.curCmd.parseFlags(); err != nil {
			p.errors.addErr(&parseError{arg: p.curToken.Literal, pos: p.pos, msg: "invalid flag"})
		}
		argu = p.parseCommand()
	case token.FLAG:
		p.parseFlag()
	case token.ILLEGAL:
		// TODO:
		p.errors.addErr(&parseError{arg: p.curToken.Literal, pos: p.pos, msg: "illegal argument"})
	default:
	}

	p.nextToken()

	return argu
}

func (p *parser) parseCommand() *argument {
	cmd := getCmd(p.curToken.Literal)

	if cmd == nil {
		p.errors.addErr(&parseError{arg: p.curToken.Literal, pos: p.pos, msg: "unknown cmd"})
		return &argument{Token: p.curToken}
	}

	if !slices.Contains(p.curCmd.command.subCmds, cmd) {
		p.errors.addErr(&parseError{arg: p.curToken.Literal, pos: p.pos, msg: "invalid cmd"})
	}

	p.curCmd = &argument{Token: p.curToken, command: cmd}
	return p.curCmd
}

func (p *parser) parseFlag() {
	flagArg := &argument{Token: p.curToken}
	p.curCmd.Flags = append(p.curCmd.Flags, flagArg)
}
