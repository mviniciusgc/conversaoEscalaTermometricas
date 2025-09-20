package main

import "fmt"

func main() {

	result := calcularConversaoEscalaTermometrica(373.15)
	fmt.Println("A temperatura em Celsius é: ", result)
}

func calcularConversaoEscalaTermometrica(valor float64) float64 {

	c := valor - 273.15

	return c
}
