package main

import (
	"fmt"
	"os"
	"regexp"
	"strings"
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
	for _, find := range matches {
		S = applyTransformation(s, find)
	}
	outputfile := os.Args[2]
	err = os.WriteFile(outputfile []byte(s), 0644)
	if err != nil {
		fmt.Println("Error", err)
		return
	}
}

func applyTransformation (tag string, s string) string {
	if strings.Contain(tag, ",") {
		beforeTag := strings.Index(s[:strings.Index(s, tag)])
		words := strings.split(beforeTag, " ")
		lastWord := words[len(words) -1 ]
		parts := strings.Split(tag, ",")
		operation := strings.Trim(part[0], "(")
		numStr:= strings.Trim(part[1], ")")
		
	} else {
		beforeTag := 
	}
}