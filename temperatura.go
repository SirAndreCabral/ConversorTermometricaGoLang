package main

import "fmt"

func CelciusParaFahrenheit(valor float64) string {
	var valorConvertido float64
	valorConvertido = (valor * 9 / 5) + 32
	return fmt.Sprintf("Resultado: %.2f", valorConvertido)
}

func FahrenheitParaCelsius(valor float64) string {
	var valorConvertido float64
	valorConvertido = (valor - 32) * 5 / 9
	return fmt.Sprintf("Resultado: %.2f", valorConvertido)
}

func KelvinParaCelsius(valor float64) string {
	var valorConvertido float64
	valorConvertido = (valor - 273.15)
	return fmt.Sprintf("Resultado: %.2f", valorConvertido)
}

func CelsiusParaKelvin(valor float64) string {
	var valorConvertido float64
	valorConvertido = (valor + 273.15)
	return fmt.Sprintf("Resultado: %.2f", valorConvertido)
}

func KelvinParaFahrenheit(valor float64) string {
	var valorConvertido float64
	valorConvertido = (valor-273.15)*9/5 + 32
	return fmt.Sprintf("Resultado: %.2f", valorConvertido)
}

func FahrenheitParaKelvin(valor float64) string {
	var valorConvertido float64
	valorConvertido = (valor-32)*9/5 + 273.15
	return fmt.Sprintf("Resultado: %.2f", valorConvertido)
}
