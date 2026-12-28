package argue

import (
	"fmt"
	"strings"

	"github.com/closeencoders/argue/token"
)

type parser struct {
	tokenizer *tokenizer

	curCmdArg *argument
	curTok    token.Token
	peekTok   token.Token

	isRunning bool

	errs errorHandler
}

type arguments []*argument

type flagArgument struct {
	FlagTok  token.Token
	ValueTok token.Token
}

type argument struct {
	Tok     token.Token
	Flags   []*flagArgument
	command *Command
}

func newParser(rootCmd *Command, tz *tokenizer) *parser {

	p := &parser{tokenizer: tz, errs: &argErrorHandler{}}
	p.curCmdArg = &argument{
		Tok:     token.Token{Literal: "root", Type: token.CMD},
		command: rootCmd,
	}

	p.nextToken()
	p.nextToken()

	return p
}

func (a *argument) execute(args []string) error {
	if a.command != nil && a.command.Run != nil {
		return a.command.Run(args)
	}
	return nil
}

// TODO: where the flags are funneled to GO's std lib. Will move to my own flag parser at some point.
func (p *parser) parseFlags() {

	a := p.curCmdArg
	if len(a.Flags) == 0 {
		return
	}

	flags := []string{}
	for _, flag := range a.Flags {
		var payload string
		if flag.ValueTok.Literal != "" {
			payload = fmt.Sprintf("%s=%s", flag.FlagTok.Literal, flag.ValueTok.Literal)
		} else {
			payload = flag.FlagTok.Literal
		}
		flags = append(flags, payload)
	}

	if err := a.command.Flags().Parse(flags); err != nil {
		p.errs.add(err)
	}
}

func (p *parser) nextToken() {
	p.curTok = p.peekTok
	p.peekTok = p.tokenizer.nextToken()
}

func (p *parser) parseArguments() arguments {

	p.isRunning = true
	arguments := arguments{}
	arguments = append(arguments, p.curCmdArg)

	for p.curTok.Type != token.EOF {

		if !p.isRunning {
			break
		}

		argument := p.parseArgument()
		if argument != nil {
			arguments = append(arguments, argument)
		}
	}

	if p.isRunning {
		p.parseFlags()
	}

	return arguments
}

func (p *parser) parseArgument() *argument {

	var argument *argument

	switch p.curTok.Type {
	case token.CMD:
		p.parseFlags()
		argument = p.parseCommand()

	case token.FLAG:
		p.parseFlag()

	case token.ILLEGAL:
		p.errs.add(&parseError{arg: p.curTok.Literal, pos: p.curTok.Pos - 1, msg: "illegal argument"})

	case token.EOF:
		break

	default:
		p.errs.add(&parseError{arg: p.curTok.Literal, pos: p.curTok.Pos - 1, msg: "unknown argument"})
	}

	p.nextToken()
	return argument
}

// An invalid command will halt parsing as it becomes difficult to know if anything following it is valid.
// TODO: At some point I will add anticipation and recovery functionality for better diagnostics.
//
// [command --flag value] vs [command --flag subcommand --flag]
func (p *parser) parseCommand() *argument {

	cmd := p.curCmdArg.command.findSubCmd(p.curTok.Literal)
	if cmd == nil {
		p.errs.add(&parseError{arg: p.curTok.Literal, pos: p.curTok.Pos - 1, msg: "invalid use of command"})
		p.isRunning = false
		return &argument{Tok: p.curTok, command: cmd}
	}
	p.curCmdArg = &argument{Tok: p.curTok, command: cmd}
	return p.curCmdArg
}

// Invalid flags will not halt parsing unless a panic do to sever failure like an invalid pointer.
// TODO: Because flags are being funneled into the Go std lib for final value the parsing,the diagnostic data is not as reliable yet.
//
// [--flag value] vs [--flag = value] vs [--flag=value]
func (p *parser) parseFlag() {

	flagArg := &flagArgument{FlagTok: p.curTok}
	p.curCmdArg.Flags = append(p.curCmdArg.Flags, flagArg)

	if p.peekTok.Type == token.ASSIGN {
		p.nextToken()
		if strings.Contains(flagArg.FlagTok.Literal, token.ASSIGN) {
			p.errs.add(&parseError{arg: p.curTok.Literal, pos: p.curTok.Pos - 1, msg: "invalid use of flag assignment"})
		}
	}

	if p.peekTok.Type == token.VALUE {
		p.nextToken()
		flagArg.ValueTok = p.curTok
	}
}
