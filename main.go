package main

import (
	"fmt"
	"os"
	"strconv"
)

var numeros []int

func lerInteiroDiabo(prompt string) int {
	for {
		fmt.Print(prompt)
		var input string
		_, err := fmt.Scanln(&input)

		num, err := strconv.Atoi(input)
		if err != nil {
			fmt.Println("Entrada inválida. Por favor, digite APENAS números inteiros.")
			continue
		}
		return num
	}
}

func adicionarNumero() {
	num := lerInteiroDiabo("Digite o número inteiro a adicionar: ")

	if num < 0 {
		fmt.Println("Erro: Números negativos não são permitidos.")
		return
	}

	numeros = append(numeros, num)
	fmt.Printf("Número %d adicionado com sucesso.\n", num)
}

func listarNumeros() {
	if len(numeros) == 0 {
		fmt.Println("A lista está vazia.")
		return
	}
	fmt.Println("Números na lista:", numeros)
}

func removerPorIndice() {
	if len(numeros) == 0 {
		fmt.Println("A lista está vazia.")
		return
	}
	listarNumeros()

	indice := lerInteiroDiabo(fmt.Sprintf("Digite o índice (0 a %d) do número a remover: ", len(numeros)-1))

	if indice < 0 || indice >= len(numeros) {
		fmt.Println("Erro: Índice inválido ou fora dos limites da lista.")
		return
	}

	numeros = append(numeros[:indice], numeros[indice+1:]...)
	fmt.Println("Número removido com sucesso.")
}

func limparLista() {
	if len(numeros) == 0 {
		fmt.Println("A lista já está vazia.")
		return
	}
	numeros = []int{}
	fmt.Println("Lista limpa com sucesso.")
}

func calcularEstatisticas(lista []int) (min, max int, media float64, err error) {
	if len(lista) == 0 {
		return 0, 0, 0.0, fmt.Errorf("A lista está vazia, não é possível calcular estatísticas")
	}

	min = lista[0]
	max = lista[0]
	soma := 0

	for _, num := range lista {
		if num < min {
			min = num
		}
		if num > max {
			max = num
		}
		soma += num
	}

	media = float64(soma) / float64(len(lista))

	return min, max, media, nil
}

func divisao(a, b int) (resultado float64, err error) {
	if b == 0 {
		return 0.0, fmt.Errorf("erro: divisão por zero não é permitida")
	}
	return float64(a) / float64(b), nil
}

func exibirMenu() {
	fmt.Println("\n--- Gerenciador de números ---")
	fmt.Println("1) Adicionar número")
	fmt.Println("2) Listar números")
	fmt.Println("3) Remover por índice")
	fmt.Println("4) Estatísticas (mínimo, máximo, média)")
	fmt.Println("5) Divisão segura (entre dois números)")
	fmt.Println("6) Limpar lista")
	fmt.Println("0) Sair")
	fmt.Print("Escolha uma opção: ")
}

func main() {
	numeros = make([]int, 0)

	for {
		exibirMenu()

		var escolha string
		_, err := fmt.Scanln(&escolha)

		if err != nil && err.Error() != "unexpected newline" {
			fmt.Printf("Erro na leitura da opção: %v\n", err)
			continue
		}

		switch escolha {
		case "1":
			adicionarNumero()
		case "2":
			listarNumeros()
		case "3":
			removerPorIndice()
		case "4":
			min, max, media, err := calcularEstatisticas(numeros)

			if err != nil {
				fmt.Println(err.Error())
			} else {
				fmt.Printf("Estatísticas:\n")
				fmt.Printf("  Mínimo: %d\n", min)
				fmt.Printf("  Máximo: %d\n", max)
				fmt.Printf("  Média: %.2f\n", media)
			}
		case "5":
			numA := lerInteiroDiabo("Digite o numerador: ")
			numB := lerInteiroDiabo("Digite o divisor: ")

			resultado, err := divisao(numA, numB)

			if err != nil {
				fmt.Println(err.Error())
			} else {
				fmt.Printf("Resultado da divisão: %.2f\n", resultado)
			}
		case "6":
			limparLista()
		case "0":
			fmt.Println("Encerrando o gerenciador de números. 再见!")
			os.Exit(0)
		default:
			fmt.Println("Opção inválida. Tente novamente.")
		}
	}
}
