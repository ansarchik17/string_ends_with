package main

import "fmt"

func main() {
	fmt.Println(solution("abcd", "cd"))
}

func solution(str, ending string) bool {
	compare := str[len(str)-len(ending) : len(str)]
	if len(ending) > len(str) {
		return false
	}
	if compare == ending {
		return true
	} else {
		return false
	}
}
