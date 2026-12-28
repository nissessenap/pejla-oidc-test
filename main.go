package main

import "fmt"

func main() {
	fmt.Println(size(7))
}

func size(n int) string {
	if n > 5 {
		return "large"
	}
	return "small"
}
