package main

import (
	"fmt"

	stringslib "github.com/bleedya/learningModules/stringsLib"
)

func main() {
	randomString := "Sou o Quim e tenho doze anos"
	if stringslib.IsAlphanumeric(randomString) {
		fmt.Println("Sou alfanumérico")
		return
	}
	fmt.Println("Não sou alfanumérico")
	fmt.Println("versão 1.0.0")
}
