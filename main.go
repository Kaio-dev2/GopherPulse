package main

import (
	"fmt"
	"net/http"
	"os"
)

func main() {
	exibirIntroducao()

	// LÓGICA DE REPETIÇÃO: O 'for' sem nada cria um loop infinito.
	// O programa só morre se chamarmos o os.Exit() ou dermos Ctrl+C.
	for {
		exibirMenu()
		comando := lerComando()

		// LÓGICA DE DECISÃO: Switch é ideal para múltiplas opções fixas.
		switch comando {
		case 1:
			iniciarMonitoramento()
		case 2:
			fmt.Println("Exibindo Logs...")
		case 0:
			fmt.Println("Saindo do programa...")
			os.Exit(0) // Código 0 indica "Sucesso/Saída limpa" para o S.O.
		default:
			fmt.Println("Não conheço este comando")
		}
	}
}

func exibirIntroducao() {
	nome := "Kaio"
	versao := 1.2
	fmt.Println("Olá, sr.", nome, "- Bem-vindo ao GopherPulse")
	fmt.Println("Versão atual:", versao)
}

func exibirMenu() {
	fmt.Println("\n---------------------------")
	fmt.Println("1- Iniciar Monitoramento")
	fmt.Println("2- Exibir Logs")
	fmt.Println("0- Sair do Programa")
	fmt.Print("Escolha uma opção: ")
}

func lerComando() int {
	var comandoLido int
	// SINTAXE DE PONTEIRO: O '&' diz ao Scan exatamente onde na MEMÓRIA
	// ele deve gravar o número que você digitar.
	fmt.Scan(&comandoLido)
	return comandoLido
}

func iniciarMonitoramento() {
	fmt.Println("Monitorando sites selecionados...")

	// SINTAXE DE SLICE: []string é uma lista dinâmica.
	sites := []string{
		"https://www.google.com",
		"https://www.github.com",
		"https://www.site-inexistente-teste.com",
	}

	// 'range' percorre o slice. O '_' ignora o índice que não vamos usar agora.
	for _, site := range sites {
		testaSite(site)
	}
}

func testaSite(site string) {
	resp, err := http.Get(site)

	if err != nil {
		// Diferente do código anterior, aqui não usamos os.Exit(-1)
		// Usamos 'return' para parar ESTE teste e continuar para o próximo site.
		fmt.Printf("ERRO: O site %s falhou na conexão: %v\n", site, err)
		return
	}

	if resp.StatusCode == 200 {
		fmt.Printf("Sucesso: %s está ONLINE\n", site)
	} else {
		fmt.Printf("Alerta: %s retornou status %d\n", site, resp.StatusCode)
	}
}
