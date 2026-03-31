package main

import "fmt"

func main() {
	const usdToEur float64 = 1.15
	const usdToRub float64 = 0.01
	eurToRub := usdToEur / usdToRub

	fmt.Println(eurToRub)
}
