package main

import (
	"fmt"
)

func LerOpcoes() string {
	opcoes := map[string]string{
		"1": "Celsius para Fahrinheit",
		"2": "Fahrinheit para Celsius",
		"3": "Fahrinheit para Kelvin",
		"4": "Kelvin para Fahrinheit",
		"5": "Celsiu para Kelvin",
		"6": "Kelvin para Celsiu",
	}

	fmt.Println("Selecione uma opção: ")
	for chave, valor := range opcoes {
		fmt.Printf("%s - %s\n", chave, valor)
	}

	var escolha string
	fmt.Print("Digite o número da opção:")
	fmt.Scan(&escolha)

	_, existe := opcoes[escolha]
	if !existe {
		fmt.Println("Opções inválida")
		return ""
	}
	return escolha
}
