package main

import (
	"bufio"
	"os"

	"github.com/HiVeOFFyt/Assignment-1-Go/library"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	lib := library.NewLibrary()
	lib.RunMenu(scanner)
}
