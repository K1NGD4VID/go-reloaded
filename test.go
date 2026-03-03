package main

import (
	"fmt"
	"regexp"
)

func main() {
    re := regexp.MustCompile(` ([aA]) ([aeiouAEIOUhH])`)
    s := "bearing a untold story"
    fmt.Println(re.FindAllString(s, -1))
    fmt.Println(re.ReplaceAllString(s, " an $2"))
}