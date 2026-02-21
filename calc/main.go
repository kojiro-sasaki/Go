package main

import "fmt"

func main() {
	var number1, number2 int
	fmt.Print("Enter two number :")
	fmt.Scan(&number1, &number2)

	fmt.Println("Enter operation(+,-,*,/ : )")
	var operation string
	fmt.Scan(&operation)

	switch operation {
	case "+":
		fmt.Println("Sum:", number1+number2)
	case "-":
		fmt.Println("Difference:", number1-number2)
	case "*":
		fmt.Println("Multiply:", number1*number2)
	case "/":
		if number2 == 0 {
			fmt.Println("Cannot be divided by 0")
		} else {
			fmt.Println("Divide :", float64(number1)/float64(number2))
		}
	}
}
