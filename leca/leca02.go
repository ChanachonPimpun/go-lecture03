package leca

import (
	"fmt"
)

func Func02() {
	//Variable, Data type
	fullname := "Dude CU"

	age := 20

	fmt.Println(fullname, "Age = ", age)
}

func Func03() {
	num1, num2, num3 := 10, 20, 30
	fmt.Println(num1, num2, num3)

	var num4, num5, num6 int = 40, 50, 60
	fmt.Println(num4, num5, num6)

	data1, data2, data3 := "A", 20, true
	fmt.Println(data1, data2, data3)

	//ใช้ var กำหนด type ด้วย ค่า ด้วย

}
