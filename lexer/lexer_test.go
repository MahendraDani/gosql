package lexer

import (
	"testing"

	"github.com/MahendraDani/gosql/token"
)

func TestNewToken(t *testing.T) {
	input := "SELECT name FROM users;"

	tests := []struct {
		expectedType    token.TokenType
		expectedLiteral string
	}{
		{token.SELECT, "SELECT"},
		{token.IDENTIFIER, "name"},
		{token.FROM, "FROM"},
		{token.IDENTIFIER, "users"},
		{token.SEMICOLON, ";"},
	}

	lexer := NewLexer(input)

	for i, tt := range tests {
		tok := lexer.NextToken()

		if tok.Type != tt.expectedType {
			t.Fatalf("tests[%d] - tokentype wrong. expected=%q, got=%q", i, tt.expectedType, tok.Type)
		}

		if tok.Literal != tt.expectedLiteral {
			t.Fatalf("tests[%d] - literal wrong. expected=%q, got=%q", i, tt.expectedLiteral, tok.Literal)
		}
	}
}
