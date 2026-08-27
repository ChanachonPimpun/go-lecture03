package lecb

import "fmt"

func Func03() {
	//Loop - for

	// var i int
	// for i = 1 ; i < 5; i++ {
	for i := 1; i <= 5; i++ {
		fmt.Println(i, "Hello")
	}
	fmt.Println("--------------------")

	j := 1
	for j <= 5 {
		fmt.Println(j, "Hello")
		j++
	}
}
