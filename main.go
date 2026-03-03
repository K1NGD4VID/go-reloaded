package main

import (
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
)
func main () {
	inputfile := os.Args[1]
	data, err := os.ReadFile(inputfile)
	if err != nil {
		fmt.Println("Error reading file:", err)
		return
	}
	s := string(data)
	re  := regexp.MustCompile(`\(.+?\)`)
	matches := re.FindAllString(s, -1)
	for _, find := range matches {
		s = applyTransformation(find, s)
	}
fmt.Println(s)
}

func applyTransformation(tag string, s string) string {
	if strings.Contains(tag, ",") {
		beforeTag := strings.TrimSpace(s[:strings.Index(s, tag)])
		words := strings.Split(beforeTag, " ")
		parts := strings.Split(tag, ",")
		operation := strings.Trim(parts[0], "(")
		numStr := strings.Trim(parts[1], ")")

		num, err := strconv.Atoi(strings.TrimSpace(numStr))
		if err != nil {
			fmt.Println("Error converting:", err)
			return s
		}
		originalChunk := strings.Join(words[len(words) -num:], " ")
		targetWords := words[len(words)-num:]
		for i:= 0; i < len(targetWords);i++ {
			switch operation {
			case "cap":
				targetWords[i] = capitalize(targetWords[i])
			case "low" :
				targetWords[i] = strings.ToLower(targetWords[i])
			case "up":
				targetWords[i] = strings.ToUpper(targetWords[i])
			}
		}
		trasnsformedChunk := strings.Join(targetWords, " ")
		s = strings.Replace(s, originalChunk + " " + tag, trasnsformedChunk, 1)

	} else {
		beforeTag := strings.TrimSpace(s[:strings.Index(s, tag)])
		words := strings.Split(beforeTag, " ")
		lastWord := words[len(words)-1]
	
		switch tag {
			case "(up)": 
		
		s  = strings.Replace(s, lastWord + " " + tag, strings.ToUpper(lastWord), 1)
		// s = strings.ReplaceAll(s, lastWord, strings.ToUpper(lastWord))
		case "(cap)": 
		
		s  = strings.Replace(s, lastWord + " " + tag, capitalize(lastWord), 1)
		case "(low)" :
			s  = strings.Replace(s, lastWord + " " + tag, strings.ToLower(lastWord), 1)
		case "(hex)" :
			num, err := strconv.ParseInt(lastWord, 16, 64)
			if err != nil {
				return s 
			}
			result := fmt.Sprintf("%d", num)
			s = strings.Replace(s, lastWord + " " + tag, result, 1)

		case "(bin)":
			num, err := strconv.ParseInt(lastWord, 2, 64)
			if err != nil {
				return s 
			}
			result := fmt.Sprintf("%d", num)
			s = strings.Replace(s, lastWord + " " + tag, result, 1)
			
		}

}
	return s
}
func capitalize (s string) string {
	s = strings.ToUpper(string(s[0])) + strings.ToLower(s[1:])
	return s
}

func fixPunctuation(s string) string.

// func main() {
// 	inputfile  :=  os.Args[1]
// 	data, err := os.ReadFile(inputfile)
// 	if err != nil {
// 		fmt.Println("Error reading file:", err)
// 		return
// 	}
// 	s := string(data)
// 		re := regexp.MustCompile(`\(.+?\)`)

// 	matches := re.FindAllString(s, -1)
// 	for _, find := range matches {
// 		s = applyTransformation(find, s)
// }
// }

// func applyTransformation(tag string, s string) string {
//     if strings.Contains(tag, ",") {
// fmt.Println("tag with number")
// } else {
// fmt.Println("simple tag")
// }
// return s
// }
// 	s := 
// 	words := strings.Split(s, " ")


// 	for _, word := range words {
// 		fmt.Println(word)
// 		if strings.HasPrefix(word, "(") {
// 			fmt.Println("Found a match")
// 	}
// }
// }	fmt.Println(string(data))