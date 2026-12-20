# AI usage

Tool: Claude Code (model Claude Opus 5.5).

The tool generated code, not only ideas or debugging help:

- `library/library.go`: `ReturnBook` and `ListAvailableBooks`
- `library/menu.go`: the whole file
- `shapes/shapes.go`: the whole file
- `company/company.go`: the whole file
- `bank/bank.go` and `bank/menu.go`: the whole files
- `main.go`: the top-level menu
- `README.md` and this file
- `DECISIONS.md`: the answers to the five prompts were drafted with an AI tool; Claude Code checked them against the code, edited them and translated them into English

It also ran the program to test it, made most of the Git commits and set up the GitHub repository connection.

Claude Code did not write the initial project structure, the `Book` and `Library` structs, `NewLibrary`, `AddBook` or `BorrowBook`.
