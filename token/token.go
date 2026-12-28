package token

type TokenType string

type Token struct {
	Literal string
	Type    TokenType
	Pos     int
}

const (
	ILLEGAL = "ILLEGAL"
	EOF     = "EOF"

	CMD   = "CMD"
	FLAG  = "FLAG"
	VALUE = "VALUE"

	INT = "INT"

	ASSIGN = "="
	COMMA  = ","

	LPAREN = "("
	RPAREN = ")"
)
