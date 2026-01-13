package main

import "fmt"

func main() {
	frutas := [] string{"Maçã,", "Banana,", "Morango,", "Uva."}

	//Criar um subslice, pegando do indice de 1 a 3
	subslice := frutas[1:4]

	fmt.Println("Subslice de frutas:", subslice)

	subslice[0] = "Manga"

	fmt.Println("Slice de frutas após a modiicação:", frutas)
}