package main

import (
	"fmt"

	app "github.com/sahaj279/ratingService/cmd"
)

func main() {
	err := app.Start()
	if err != nil {
		fmt.Printf("\nerror in service: %v\n ", err)
	}
}
