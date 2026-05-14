package main

import (
	"fmt"
)

func StackTwo(top []string, bottom []string) []string {
	result := make([]string, len(top)+len(bottom))
	copy(result, top)
	copy(result[len(top):], bottom)
	return result
}
func StackAll(blocks [][]string) []string {
	result := []string{}
	for _, r := range blocks {
		result = StackTwo(result, r)
	}
	return result
}

func main(){
	fmt.Println(StackAll([][]string{}))
}