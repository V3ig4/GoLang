package main

import "fmt"

func main(){
	var notas = [5]float64{7.5, 8.3, 9.0, 5.75, 6.4}

	soma := notas[0] + notas[1] + notas[2] + notas[3] + notas[4]
	//36.9 / 5

	fmt.Println("Soma das notas é: ", soma)

	//fmt.Println(len(notas))

	media := soma / float64(len(notas))

	fmt.Printf("Média das notas: %.f" , media)
}