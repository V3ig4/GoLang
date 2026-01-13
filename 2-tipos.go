package main

import "fmt"

func main (){
	//Tipo de dado inteiro
	var idade int = 23
	//Tipo de dado com ponto flutuante
	var altura float64 = 1.78
	//Tipo de dado booleano(true or false)
	var MaiorDeIdade bool= idade >= 18
	//Tipo String
	var nome string = "Igor Veiga"
	fmt.Println("nome:")
	fmt.Println(nome)
	fmt.Println("Dados Pessoais")
	fmt.Println("idade:")
	fmt.Println(idade)
	fmt.Println("altura:")
	fmt.Println(altura)
	fmt.Println("Maior de Idade?")
	fmt.Println(MaiorDeIdade)

	fmt.Println(fmt.Sprintf("%T", MaiorDeIdade))
}