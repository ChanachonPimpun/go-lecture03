package lecb

import "fmt"

func Func01() {
	//Control flow (Condition if, if-else, if-else if)
	if 10 < 20 {
		fmt.Println("OHHH!")
	}
	///////////////////////////
	if 100+200 == 300-100 {
		fmt.Println("HAAAAA!")
	} else {
		fmt.Println("NOOOO!")
	}
	///////////////////////////
	if score := 75; score > 80 {
		fmt.Println("A")
	} else if score > 60 {
		fmt.Println("B")
	} else if score > 40 {
		fmt.Println("C")
	} else {
		fmt.Println("F")
	}
}
