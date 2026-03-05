package main

import (
	"fmt"
	"os"
	"regexp"
)

func main () {

	if len(os.Args) > 2 {
		fmt.Println("usage : go run main.go saple.txt")
	}
	inputfile := 

	s := string(data)
	re := regexp.MustCompile(`\(.+?\)`)
	s = re.FindAllString(s, matches)
	fmt.Println(matches)

}