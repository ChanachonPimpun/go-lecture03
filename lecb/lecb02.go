package lecb

import "fmt"

func Func02() {
	u := "sau"

	switch u {
	case "sau":
		fmt.Println("South East Asia University")
	case "c":
		fmt.Println("China")
	case "d":
		fmt.Println("Dog")
	}

	fmt.Println("wow wowo wwewee")

	var socre int = 0
	switch {
	case socre > 80, socre == 0:
		fmt.Println("A")
	case socre > 60:
		fmt.Println("B")
	case socre > 40:
		fmt.Println("C")
	default:
		fmt.Println("F")
	}
}
