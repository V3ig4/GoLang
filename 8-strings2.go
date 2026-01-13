package main

import (
	"fmt"
	"strings"
)

func main(){
	movieName := "Avengers"
	movieName2 := "avengers"
// Go é case sensitive
	fmt.Println(movieName == movieName2)

	movieDescription := `
Avengers é um filme de heróis considerado 
um dos melhores filmes de heróis já criados
`
	
	fmt.Println(strings.ToUpper(movieDescription))//Convertendo texto para Maiúsculo

	fmt.Println(strings.ToLower(movieDescription))//Convertendo texto para Minúsculo

	fmt.Println(strings.Title(movieDescription))// Converte a primeira Letra em maiúsculo

	fmt.Println(strings.Index(movieName2, "s"))//Encontra a posição de um caractere

	fmt.Println(strings.Count(movieDescription, "a"))// Conta o número de occorencias de um caractere

	fmt.Println(strings.ReplaceAll(movieDescription, "filme" , "série"))// Como substituir um elemento por outro
}