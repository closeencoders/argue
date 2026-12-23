package token

type TokenType string

type Token struct {
	Literal string
	Type    TokenType
}

const (
	ILLEGAL = "ILLEGAL"
	EOF     = "EOF"

	CMD  = "CMD"
	FLAG = "FLAG"

	INT = "INT"

	ASSIGN = "="
	COMMA  = ","

	LPAREN = "("
	RPAREN = ")"
)
