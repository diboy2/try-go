package main

import (
	"golang.org/x/tour/wc"
	"fmt"
	"strings"
)

func WordCount(s string) map[string]int {
    splitStrings := strings.Split(s, " ")
	wordCount := make(map[string]int)
    fmt.Printf("%q\n", splitStrings )
	for _,v := range splitStrings {
	   elem,ok := wordCount[v]
	   if ok == false {
	    wordCount[v] = 1
	   } else {
	   	wordCount[v]+=1
	   }
	}
	
	return wordCount
}

func main() {
	wc.Test(WordCount)
}
