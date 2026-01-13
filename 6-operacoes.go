package main

import "fmt"

func main(){
	var num1, num2 int

	fmt.Println("Informe o primeiro número:")
	fmt.Scan(&num1)

	fmt.Println("Informe o segundo número:")
	fmt.Scan(&num2)

	//Aritméticos

	soma := num1 + num2
	sub := num1 - num2
	mult := num1 * num2
	div := num1 / num2
	mod := num1 % num2

	fmt.Printf("Soma de %d + %d = %d\n" , num1 , num2 , soma)
	fmt.Printf("Subtração de %d - %d = %d\n" , num1 , num2 , sub)
	fmt.Printf("Multiplicação de %d * %d = %d\n" , num1 , num2 , mult)
	fmt.Printf("Divisão de %d / %d = %d \n" , num1 , num2 , div)
	fmt.Printf("Resto da divisão de %d / %d = %d\n" , num1 , num2 , mod)

	// Atribuição
	num1 += 1 //num1 + num1 + 1
	num1 -= 1 //num1 - num1 - 1
	num1 *= 1 //num1 * num1 * 1
	num1 /= 1 //num1 /num1 / 1

	fmt.Println("Valor final de num1 após alterações de atribuição:" , num1)

	//Comparação
	bigger := num1 > num2
	smaller := num1 < num2
	equal := num1 == num2
	different := num1 != num2
	biggerEqual := num1 >= num2
	smallerEqual := num1 <= num2

	fmt.Printf("O número %d é maior que %d ? %v\n" , num1 , num2 , bigger)
	fmt.Printf("O número %d é menor que %d ? %v\n" , num1 , num2 , smaller)
	fmt.Printf("O número %d é igual que %d  %v\n" , num1 , num2, equal)
	fmt.Printf("O número %d é diferente de %d ? %v\n" , num1 , num2 , different)
	fmt.Printf("O número %d é maior ou igual que %d ? %v\n" , num1 , num2 , biggerEqual)
	fmt.Printf("O númeri %d menor ou igual que %d ? %v\n" , num1 , num2 , smallerEqual)
}