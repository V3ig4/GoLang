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
	//fmt.Println("&")
	line := "&"
	fmt.Println(strings.Repeat(line, 01))
	fmt.Println(movieDescription)

	//Verifica se uma palavra existe dentro de uma string
	fmt.Println(strings.Contains(movieDescription, "Avengers"))
	fmt.Println(strings.Contains(movieDescription, "heróis"))
}