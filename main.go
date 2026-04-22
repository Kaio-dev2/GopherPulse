// Todo programa executável em Go deve começar com o 'package main'.
package main

// O 'import' traz ferramentas prontas da biblioteca padrão do Go.
import (
	"fmt"      // Permite formatar e imprimir texto no console.
	"net/http" // Contém as funções para comunicação via protocolo HTTP (web).
	"os"       // Permite interagir com o Sistema Operacional (ex: fechar o programa).
)

func main() {
	// Imprime uma mensagem inicial no terminal.
	fmt.Println("--- Gopher Pulse: Iniciando monitoramento ---")

	// Criamos uma variável 'site' que armazena o endereço que queremos testar.
	site := "https://www.google.com"

	// http.Get tenta fazer uma requisição para o site.
	// Ele devolve dois valores: a resposta (resp) e um erro (err).
	resp, err := http.Get(site)

	// --- TRATAMENTO DE ERRO ---
	// 'nil' significa nulo. Se 'err' NÃO for nulo (!= nil), algo deu errado na rede.
	if err != nil {
		fmt.Println("Ocorreu um erro ao tentar acessar o site:", err)

		// os.Exit(-1) encerra o programa imediatamente com um código de erro.
		os.Exit(-1)
	}

	// Se chegamos aqui, a conexão funcionou.
	// Verificamos o StatusCode (200 significa que o site está respondendo OK).
	if resp.StatusCode == 200 {
		// %s é um espaço reservado para a String (texto) da variável 'site'.
		fmt.Printf("Sucesso!! , o site %s está online!\n", site)
	} else {
		// %d é um espaço reservado para o número inteiro do StatusCode.
		fmt.Printf("Alerta, site %s retornou o status %d\n", site, resp.StatusCode)
	}
}
