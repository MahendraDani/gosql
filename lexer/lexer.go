package lexer

import (
	"github.com/MahendraDani/gosql/token"
)

type Lexer struct {
	input        string
	position     int
	nextPosition int
	ch           byte
}

func NewLexer(input string) *Lexer {
	lex := &Lexer{input: input}
	lex.readChar()
	return lex
}

func (lex *Lexer) readChar() {
	if lex.nextPosition >= len(lex.input) {
		lex.ch = 0 // EOF
	} else {
		lex.ch = lex.input[lex.nextPosition]
	}

	lex.position = lex.nextPosition
	lex.nextPosition += 1
}

func (lex *Lexer) NextToken() token.Token {
	var tok token.Token
	lex.skipWhitespace()

	switch lex.ch {
	case ';':
		tok = token.NewToken(token.SEMICOLON, lex.ch)
	case ',':
		tok = token.NewToken(token.COMMA, lex.ch)
	case '(':
		tok = token.NewToken(token.LPAREN, lex.ch)
	case ')':
		tok = token.NewToken(token.RPAREN, lex.ch)
	case '=':
		// determine if only = or == token?
		if lex.peekChar() == '=' {
			ch := lex.ch
			lex.readChar()
			tok = token.Token{
				Type:    token.EQ,
				Literal: string(ch) + string(lex.ch),
			}
		} else {
			tok = token.NewToken(token.ASSIGN, lex.ch)
		}
	case '!':
		// determine if only ! or != token?
		if lex.peekChar() == '=' {
			ch := lex.ch
			lex.readChar()
			tok = token.Token{
				Type:    token.NEQ,
				Literal: string(ch) + string(lex.ch),
			}
		} else {
			tok = token.NewToken(token.BANG, lex.ch)
		}
	case '>':
		tok = token.NewToken(token.GT, lex.ch)
	case '<':
		tok = token.NewToken(token.LT, lex.ch)
	case 0:
		tok.Literal = ""
		tok.Type = token.EOF
	default:
		if isLetter(lex.ch) {
			tok.Literal = lex.readIdentifier()
			tok.Type = token.LookupIdentifier(tok.Literal)
			return tok
		} else {
			tok = token.NewToken(token.ILLEGAL, lex.ch)
		}
	}
	lex.readChar()
	return tok
}

func (lex *Lexer) skipWhitespace() {
	for lex.ch == ' ' || lex.ch == '\t' || lex.ch == '\n' || lex.ch == '\r' {
		lex.readChar()
	}
}

func (lex *Lexer) readIdentifier() string {
	position := lex.position
	for isLetter(lex.ch) {
		lex.readChar()
	}

	return lex.input[position:lex.position]
}

func (lex *Lexer) peekChar() byte {
	if lex.nextPosition >= len(lex.input) {
		return 0
	}
	return lex.input[lex.nextPosition]
}

func isLetter(ch byte) bool {
	return ('a' <= ch && ch <= 'z') || ('A' <= ch && ch <= 'Z') || ch == '_'
}
