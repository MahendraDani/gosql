package main

import (
	"github.com/MahendraDani/gosql/lexer"
)

var mp = map[string]int{
	"mango":  4,
	"apple":  5,
	"banana": 6,
}

func main() {
	lexer.NewLexer("SELECT name FROM users")
}
