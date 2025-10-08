package main

import (
	"errors"
	"fmt"
)

func adicionar(numeros *[]int) {
	var novoNumero int
	fmt.Print("Digite um número inteiro: ")
	fmt.Scanln(&novoNumero)
	*numeros = append(*numeros, novoNumero)
	fmt.Println("Número adicionado com sucesso!")
}

func listarNumeros(numeros []int) {
	if len(numeros) == 0 {
		fmt.Println("Nenhum número cadastrado.")
		return
	}
	fmt.Print("Números: ")
	for _, valor := range numeros {
		fmt.Printf("%d ", valor)
	}
	fmt.Println()

	fmt.Print("Índices: ")
	for i := range numeros {
		fmt.Printf("%d ", i)
	}
	fmt.Println()
}

func removerPorIndice(numeros *[]int) {
	if len(*numeros) == 0 {
		fmt.Println("Lista vazia.")
		return
	}

	listarNumeros(*numeros)

	var indice int
	fmt.Print("Digite o índice a ser removido: ")
	fmt.Scanln(&indice)

	if indice < 0 || indice >= len(*numeros) {
		fmt.Println("Índice fora do intervalo.")
		return
	}

	*numeros = append((*numeros)[:indice], (*numeros)[indice+1:]...)
	fmt.Println("Número removido com sucesso!")
}

func limparLista(numeros *[]int) {
	*numeros = []int{}
	fmt.Println("Lista de números limpa com sucesso!")
}

func estatisticas(numeros []int) (int, int, float64, error) {
	if len(numeros) == 0 {
		return 0, 0, 0, errors.New("lista vazia")
	}
	min, max := numeros[0], numeros[0]
	soma := 0
	for _, v := range numeros {
		if v < min {
			min = v
		}
		if v > max {
			max = v
		}
		soma += v
	}
	media := float64(soma) / float64(len(numeros))
	return min, max, media, nil
}

func divisaoSegura() {
	var a, b int
	fmt.Print("Digite o dividendo (int): ")
	fmt.Scanln(&a)
	fmt.Print("Digite o divisor (int): ")
	fmt.Scanln(&b)

	if b == 0 {
		fmt.Println("Erro: divisão por zero.")
		return
	}
	result := float64(a) / float64(b)
	fmt.Printf("Resultado: %.4f\n", result)
}

// retorna false quando o usuário escolhe sair
func menu(numeros *[]int) bool {
	fmt.Println(`
1. Adicionar um número
2. Listar números
3. Remover por índice
4. Estatísticas: mínimo, máximo e média dos números
5. Divisão segura
6. Limpar lista
0. Sair
`)
	var opcao string
	fmt.Print("Escolha uma opção: ")
	fmt.Scanln(&opcao)

	switch opcao {
	case "1":
		adicionar(numeros)
	case "2":
		listarNumeros(*numeros)
	case "3":
		removerPorIndice(numeros)
	case "4":
		min, max, media, err := estatisticas(*numeros)
		if err != nil {
			fmt.Println("A lista está vazia.")
			return true
		}
		fmt.Printf("Mínimo: %d\nMáximo: %d\nMédia: %.2f\n", min, max, media)
	case "5":
		divisaoSegura()
	case "6":
		limparLista(numeros)
	case "0":
		fmt.Println("Saindo…")
		return false
	default:
		fmt.Println("Opção inválida.")
	}
	return true
}

func main() {
	var numeros []int
	for {
		if !menu(&numeros) {
			break
		}
	}
}