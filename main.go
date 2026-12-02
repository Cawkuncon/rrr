package main

import "fmt"

func Drop() int {
	fmt.Println(10)
	return (1 / (1 - 10)) //DDDDDDDDSSSSSSS
}
func main() {
	x := Drop()
	fmt.Println(x)
}
