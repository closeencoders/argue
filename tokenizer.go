package argue

import (
	"strings"

	"github.com/closeencoders/argue/token"
)

type tokenizer struct {
	rootCmd *Command
	args    []string
	arg     string
	pos     int
}

func newTokenizer(rootCmd *Command, args []string) *tokenizer {
	return &tokenizer{rootCmd: rootCmd, args: args}
}

func (tz *tokenizer) nextToken() token.Token {

	var tok token.Token
	tz.consumeEmptyArgs()

	if strings.HasPrefix(tz.arg, "-") && len(tz.arg) > 1 {
		tok = tz.flagToken()

	} else if cmd := tz.rootCmd.findCmd(tz.arg); cmd != nil {
		tok = token.Token{Literal: tz.arg, Type: token.CMD}

	} else if tz.arg == token.EOF {
		tok = token.Token{Literal: "", Type: token.EOF}

	} else {
		tok = token.Token{Literal: tz.arg, Type: token.ILLEGAL}
	}

	tz.readArg()
	return tok
}

func (tz *tokenizer) flagToken() token.Token {

	flag := tz.arg

	if tz.peekArg() == "=" {
		flag += tz.peekArg()
		tz.readArg()

		if tz.rootCmd.findCmd(tz.peekArg()) == nil && tz.peekArg() != token.EOF {
			flag += tz.peekArg()
			tz.readArg()

		} else {
			return token.Token{Literal: flag, Type: token.ILLEGAL}
		}
	}
	return token.Token{Literal: flag, Type: token.FLAG}
}

func (tz *tokenizer) peekArg() string {
	if tz.pos+1 >= len(tz.args) {
		return token.EOF
	}
	return tz.args[tz.pos+1]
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
		if arg != "" && arg != "\r" && arg != "\n" && arg != "\t" {
			return
		}
		tz.readArg()
	}
}
