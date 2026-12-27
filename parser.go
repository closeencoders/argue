package argue

import (
	"github.com/closeencoders/argue/token"
)

type parser struct {
	tokenizer *tokenizer

	curCmd    *argument
	curToken  token.Token
	peekToken token.Token

	errs errorHandler

	pos int
}

func newParser(rootCmd *Command, tz *tokenizer) *parser {

	p := &parser{tokenizer: tz, errs: &argErrorHandler{}}
	p.curCmd = &argument{
		Token:   token.Token{Literal: "root", Type: token.CMD},
		command: rootCmd,
	}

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
	return a.command.Flags().Parse(flags)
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
	p.parseFlags()
	return program
}

func (p *parser) parseArgument() *argument {

	var argument *argument

	switch p.curToken.Type {
	case token.CMD:
		p.parseFlags()
		argument = p.parseCommand()

	case token.FLAG:
		p.parseFlag()

	case token.ILLEGAL:
		p.errs.add(&parseError{arg: p.curToken.Literal, pos: p.pos, msg: "illegal argument"})

	default:
		p.errs.add(&parseError{arg: p.curToken.Literal, pos: p.pos, msg: "illegal argument"})
	}

	p.nextToken()
	p.pos += 1

	return argument
}

func (p *parser) parseFlags() {
	if err := p.curCmd.parseFlags(); err != nil {
		p.errs.add(&parseError{arg: p.curToken.Literal, pos: p.pos, msg: "invalid flag"})
	}
}

func (p *parser) parseCommand() *argument {

	cmd := p.curCmd.command.findSubCmd(p.curToken.Literal)
	if cmd == nil {
		p.errs.add(&parseError{arg: p.curToken.Literal, pos: p.pos, msg: "invalid use of command"})
		return &argument{Token: p.curToken, command: cmd}
	}

	p.curCmd = &argument{Token: p.curToken, command: cmd}
	return p.curCmd
}

func (p *parser) parseFlag() {
	flagArg := &argument{Token: p.curToken}
	p.curCmd.Flags = append(p.curCmd.Flags, flagArg)
}
