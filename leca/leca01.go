package leca

import (
	"fmt"
)

func Func01() {
	//Variable, Data type
	var fname string
	fname = "June"

	var age int = 20

	var lname = "Honcool"

	fmt.Println(fname, "Age = ", age, lname)
	fmt.Printf("%T\n", fname)
	fmt.Printf("%T\n", lname)
	fmt.Printf("%T\n", age)
	fmt.Printf("%T\n", 21.2422)
}
