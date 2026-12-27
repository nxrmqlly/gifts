package main

import (
	"fmt"
	"log"
	"os"

	"github.com/alexedwards/argon2id"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("password not provided")
		return
	}
	hash, err := argon2id.CreateHash(os.Args[1], argon2id.DefaultParams)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(hash)
}
