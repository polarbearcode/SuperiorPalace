package main

import (
	"fmt"
	"os"
)

func run() error {
    // actual app logic here
    return nil
}

func main() {
    if err := run(); err != nil {
        fmt.Println(err)
        os.Exit(1)
    }
}