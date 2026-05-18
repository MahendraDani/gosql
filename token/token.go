package token

// define token data structure
type TokenType string

// Token:
// SELECT => (KEYWORD, )
type Token struct {
	Type    TokenType
	Literal string
}

// TOKEN => (TYPE, VALUE)
// SELECT name FROM users;
// (KEYWORD,"SELECT")
// (IDENTIFIER, "name")
// (KEYWORD, "FROM")
// (IDENTIFIER, "users")

const (
	ILLEGAL = "ILLEGAL"
	EOF     = "EOF"

	// keywords
	SELECT TokenType = "SELECT"
	INSERT TokenType = "INSERT"
	DELETE TokenType = "DELETE"
	UPDATE TokenType = "UPDATE"
	FROM   TokenType = "FROM"
	WHERE  TokenType = "WHERE"

	// Operators
	ASSIGN   TokenType = "="
	GT       TokenType = ">"
	LT       TokenType = "<"
	BANG     TokenType = "!"
	EQ       TokenType = "=="
	NEQ      TokenType = "!="
	ASTERISK TokenType = "*"

	// Symbols
	COMMA     TokenType = ","
	SEMICOLON TokenType = ";"
	LPAREN    TokenType = "("
	RPAREN    TokenType = ")"

	// identifiers => user given names
	IDENTIFIER TokenType = "IDENTIFIER"
)

// SELECT name FROM users;
var keywords = map[string]TokenType{
	"SELECT": SELECT,
	"INSERT": INSERT,
	"DELETE": DELETE,
	"UPDATE": UPDATE,
	"FROM":   FROM,
	"WHERE":  WHERE,
}

func LookupIdentifier(indent string) TokenType {
	if tok, ok := keywords[indent]; ok {
		return tok
	}
	return IDENTIFIER
}

func NewToken(tokenType TokenType, ch byte) Token {
	return Token{Type: tokenType, Literal: string(ch)}
}
