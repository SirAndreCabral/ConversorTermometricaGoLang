package main

import (
	"fmt"
	"strconv"
)

type Pessoa struct {
	Nome      string
	Sobrenome string
	Idade     int8
}

func main() {
	var opcaoSelecionada string
	var valorDigitado float64

	fmt.Println("Selecione uma opção")
	opcaoSelecionada = LerOpcoes()
	fmt.Print("Opção selecionada:", opcaoSelecionada)

	fmt.Print("\nDigite o valor a ser convertido:")
	fmt.Scan(&valorDigitado)
	fmt.Print("valor Digitado:", valorDigitado)

	opcaoSelecionadaParaInt, erro := strconv.Atoi(opcaoSelecionada)

	if erro != nil {
		fmt.Println("Erro ao converter:", erro)
		return
	}

	fmt.Println("\nNumero convertido:", opcaoSelecionadaParaInt)

	switch opcaoSelecionadaParaInt {
	case 1:
		fmt.Println("Resultado:", CelciusParaFahrenheit(valorDigitado))

	case 2:
		fmt.Println("Resultado:", FahrenheitParaCelsius(valorDigitado))

	case 3:
		fmt.Println("Resultado:", FahrenheitParaKelvin(valorDigitado))

	case 4:
		fmt.Println("Resultado:", KelvinParaFahrenheit(valorDigitado))

	case 5:
		fmt.Println("Resultado:", CelsiusParaKelvin(valorDigitado))

	case 6:
		fmt.Println("Resultado:", KelvinParaCelsius(valorDigitado))

	default:
		fmt.Println("Nenhum case foi acionado. Valor:", opcaoSelecionadaParaInt)
	}

}

/*var numeroInt1 int64
var resultado int64
var numeroInt2 int64
var numeroFloat1 float32
const numeroFloat2 float64 = 8.3

numeroFloat1 = 2.5
numeroInt1 = 5
numeroInt2 = 2

resultado = int64(soma(int(numeroInt1), int(numeroInt2)))

fmt.Println(
	"Numero inteiro 1 = ", numeroInt1,
	"\nNumero inteiro 2 = ", numeroInt2,
	"\nNumero float 1 = ", numeroFloat1,
	soma(int(numeroInt1), int(numeroInt2)),
	"\nNumero float 2 = ", numeroFloat2,
	"\nResulado1: ", resultado,
)

fmt.Println(soma(int(numeroInt1), int(numeroInt2)))

fmt.Println("\nResultado:", resultado)

pessoa1 := Pessoa{"Tiago", "Temporinm", 31}

fmt.Println("Nome:", pessoa1.Nome, "\nSobrenome:", pessoa1.Sobrenome, "\nIdade:", pessoa1.Idade)

fmt.Println(converterCelsiusParaFahrenheit(111))
*/
