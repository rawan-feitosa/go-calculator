package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	if len(os.Args[1:]) < 3 || len(os.Args[1:]) > 3 {
		fmt.Println("formato de argumentos errado, utilize da seguinte forma: 0 + 0 (argumento prefixo argumento)")
		return
	}

	primeiroArgumento, prefixo, segundoArgumento := os.Args[1:][0], os.Args[1:][1], os.Args[1:][2]
	if strings.Contains(primeiroArgumento, ",") || strings.Contains(segundoArgumento, ",") {
		fmt.Println("utilize '.' para separação decimal")
		return
	}

	primeiroNumero, err := strconv.ParseFloat(primeiroArgumento, 64)
	if err != nil {
		fmt.Println("primeiro argumento não é um numero válido, tente novamente com um numero.")
		return
	}

	segundoNumero, err := strconv.ParseFloat(segundoArgumento, 64)
	if err != nil {
		fmt.Println("segundo argumento não é um numero válido, tente novamente com um numero.")
		return
	}

	switch prefixo {
	case "+":
		fmt.Println(primeiroNumero + segundoNumero)
	case "-":
		fmt.Println(primeiroNumero - segundoNumero)
	case "*", "x":
		fmt.Println(primeiroNumero * segundoNumero)
	case "/":
		fmt.Println(primeiroNumero / segundoNumero)
	default:
		fmt.Println("prefixo invalido")
	}
}
