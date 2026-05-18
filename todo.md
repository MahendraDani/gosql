# Objectives
- [ ] Implementation of SQL-based database (relational)
- [ ] Use Go lang, to get better at it
- [ ] Full test coverage
- [ ] Scope: 
  - [ ] Working database, create a .db database file
  - [ ] Interactive REPL for executing basic SQL commands: SELECT, DELETE, UPDATE, INSERT
  - [ ] B-Tree, Parser, Tokenizer and VM are a must

AI Usage?
- The objective is not to yank all the source code from GPT, rather understand the concepts, build the architecture and implement it at low level with test cases.

# References
1. [SQLite Architecture](https://sqlite.org/arch.html)
2. [Learn Go with Tests](https://quii.gitbook.io/learn-go-with-tests)
3. [Go By Example](https://gobyexample.com/)
4. [SQL query planner](https://sqlite.org/optoverview.html)
5. [Implemting SQLite on my own](https://cstack.github.io/db_tutorial/)


library < 1 MB, it means you can run the database engine with <1 MB executable, database can be as large as required.

WAL - write-ahead log
  - The database transaction/commit is logged first as completed
  - then it is actually executed in the database.
