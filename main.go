package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

func readDig(scanner *bufio.Scanner, num string) float64 {
	for {
		fmt.Print(num)
		if !scanner.Scan() {
			fmt.Println("Ввод прерван.")
			os.Exit(1)
		}
		digitStr := scanner.Text()
		digitStr = strings.TrimSpace(digitStr)

		if digitStr == "" {
			fmt.Println("Ошибка: пустой ввод. Попробуйте снова.")
			continue
		}

		digit, err := strconv.ParseFloat(digitStr, 64)
		if err != nil {
			fmt.Println("Ошибка! Некорректно введено число!")
			continue
		}
		return digit
	}

}

func readOperator(scanner *bufio.Scanner, text string) string {
	for {
		fmt.Print(text)
		if !scanner.Scan() {
			fmt.Println("Ввод прерван.")
			os.Exit(1)
		}

		signStr := scanner.Text()
		signStr = strings.TrimSpace(signStr)
		if signStr == "" {
			fmt.Println("Ошибка: пустой ввод. Попробуйте снова.")
			continue
		}
		if len(signStr) != 1 {
			fmt.Println("Ошибка: введите только один символ: +, -, *, /, % или ^")
			continue
		}
		op := signStr[:1]
		if op != "+" && op != "-" && op != "*" && op != "/" && op != "%" && op != "^" {
			fmt.Println("Ошибка: неизвестная операция. Используйте +, -, *, /, % или ^")
			continue
		}
		return op
	}
}

func result(op string, d1, d2 float64){
	var result float64
	switch op {
		case "+":
			result = d1 + d2
		case "-":
			result = d1 - d2
		case "*":
			result = d1 * d2
		case "/":
			if d2 == 0 {
				fmt.Println("На ноль делить нельзя!")
				os.Exit(1)
			}
			result = d1 / d2
		case "%":
			if d2 == 0 {
				fmt.Println("На ноль делить нельзя!")
				os.Exit(1)
			}
			result = math.Mod(d1, d2)
		case "^":
			result = math.Pow(d1, d2)
		}
		fmt.Printf("Результат: %.2f \n", result)
}

func main() {
	confirm := "y"
	scanner := bufio.NewScanner(os.Stdin)

	fmt.Println("Здравствуй! Добро пожаловать в мой калькулятор!")
	fmt.Println("На данный момент поддерживаются простые выражение из двух чисел  и знаков +, -, *, /, % или ^.")

	for confirm == "y" {
		digit1 := readDig(scanner, "Введите первое число: ")
		digit2 := readDig(scanner, "Введите второе число: ")
		operator := readOperator(scanner, "Введите операцию (+, -, *, /, %, ^): ")
		result(operator, digit1, digit2)
		fmt.Print("Хотите продолжить? (y/n) ")
		scanner.Scan()
		confirm = scanner.Text()
		if confirm != "y" && confirm != "n" {
			fmt.Print("Ошибка ввода подтверждения!")
			return
		} else if confirm == "n" {
			fmt.Print("Спасибо за использование программы!")
		}
	}

}
