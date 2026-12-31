package argue

import (
	"strings"

	"github.com/closeencoders/argue/token"
)

type tokenizer struct {
	rootCmd *Command
	args    []string
	arg     string
	prevTok token.Token
	pos     int
}

func newTokenizer(rootCmd *Command, args []string) *tokenizer {
	return &tokenizer{rootCmd: rootCmd, args: args}
}

func (tz *tokenizer) nextToken() token.Token {

	var tok token.Token
	tz.consumeEmptyArgs()
	tz.arg = strings.TrimSpace(tz.arg)

	switch {
	case strings.HasPrefix(tz.arg, "-") && len(tz.arg) > 1:
		tok = token.Token{Literal: tz.arg, Type: token.FLAG, Pos: tz.pos}

	case tz.rootCmd.FindCmdByName(tz.arg) != nil:
		tok = token.Token{Literal: tz.arg, Type: token.CMD, Pos: tz.pos}

	case tz.arg == token.ASSIGN:
		tok = token.Token{Literal: tz.arg, Type: token.ASSIGN, Pos: tz.pos}

	case tz.arg == token.EOF:
		tok = token.Token{Literal: tz.arg, Type: token.EOF, Pos: tz.pos}

	case tz.prevArgAllowsAssignment():
		// TODO: Type assertion instead of value
		tok = token.Token{Literal: tz.arg, Type: token.VALUE, Pos: tz.pos}

	default:
		tok = token.Token{Literal: tz.arg, Type: token.ILLEGAL, Pos: tz.pos}
	}

	tz.prevTok = tok
	tz.readArg()
	return tok
}

func (tz *tokenizer) prevArgAllowsAssignment() bool {
	if tz.prev().Type == token.ASSIGN {
		return true
	}
	if tz.prev().Type == token.FLAG {
		return true
	}
	return false
}

func (tz *tokenizer) prev() token.Token {
	if tz.pos < 1 {
		return token.Token{Literal: "", Type: "NA"}
	}
	return tz.prevTok
}

func (tz *tokenizer) readArg() {
	if tz.pos >= len(tz.args) {
		tz.arg = token.EOF
	} else {
		tz.arg = tz.args[tz.pos]
		tz.pos += 1
	}
}

func (tz *tokenizer) consumeEmptyArgs() {
	for {
		arg := strings.TrimSpace(tz.arg)
		if arg != "" || arg == token.EOF {
			return
		}
		tz.readArg()
	}
}
