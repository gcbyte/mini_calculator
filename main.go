package main

import "fmt"

func main() {
	var num1, num2 float64
	var opt string

	fmt.Println("Welcome, enter your first number")
	_, err := fmt.Scanf("%v", &num1)

	if err != nil {
		fmt.Println("Invalid first number")
		return
	}

	fmt.Println("Enter an operator: (+-*/)")
	fmt.Scanf("%v", &opt)

	if opt != "+" && opt != "-" && opt != "*" && opt != "/" {
		fmt.Println("Invalid operator", opt)
		return
	}

	fmt.Println("Enter second number")
	_, err = fmt.Scanf("%v", &num2)

	if err != nil {
		fmt.Println("Invalid second number")
		return
	}

	switch opt {
	case "+":
		fmt.Printf("%v + %v = %v\n", num1, num2, num1+num2)
	case "-":
		fmt.Printf("%v - %v = %v\n", num1, num2, num1-num2)
	case "*":
		fmt.Printf("%v * %v = %v\n", num1, num2, num1*num2)
	case "/":
		fmt.Printf("%v / %v = %v\n", num1, num2, num1/num2)
	}
}
