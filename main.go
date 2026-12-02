package main

import "fmt"

func Drop() int {
	return (1 / (1 - 5))
}
func main() {
	x := Drop()
	fmt.Println(x)
}
