// Pacote main
package main

// Importações
import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strconv"

	_ "github.com/go-sql-driver/mysql"
	"github.com/joho/godotenv"
)

// Struct Produto
type Produto struct {
	ID        uint    `json:"id"`
	Nome      string  `json:"nome"`
	Categoria string  `json:"categoria"`
	Valor     float64 `json:"valor"`
}

// Função principal
func main() {
	// Função de conexão
	db := conexao()

	// Quando a API for encerrada, a conexão será fechada
	defer db.Close()

	// Gerenciar os endpoints
	http.HandleFunc("GET /", helloWorld)
	http.HandleFunc("POST /produtos", cadastrarProdutoEP(db))
	http.HandleFunc("GET /produtos", listarProdutosEP(db))
	http.HandleFunc("GET /produtos/{codigo}", retornarProdutoViaIdEP(db))
	http.HandleFunc("PUT /produtos/{codigo}", alterarProdutoEP(db))
	http.HandleFunc("DELETE /produtos/{codigo}", removerProdutoEP(db))

	// Configurar o servidor
	http.ListenAndServe(":8080", corsMiddleware(http.DefaultServeMux))
}

// Função Middleware para gerenciar e liberar as permissões de CORS
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		// 1. Permitir requisições de qualquer origem (Frontend)
		w.Header().Set("Access-Control-Allow-Origin", "*")

		// 2. Definir quais métodos HTTP externos são aceitos pela API
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")

		// 3. Definir os cabeçalhos permitidos nas requisições (obrigatório para JSON)
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		// 4. Tratar a requisição preflight (pedido de verificação prévia do navegador)
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		// Se tudo estiver certo, passa a requisição adiante para as nossas rotas
		next.ServeHTTP(w, r)
	})
}

// Função para efetuar a conexão com o banco MySQL
func conexao() *sql.DB {
	_ = godotenv.Load()

	dsn := os.Getenv("DB_DSN")

	// dsn := os.Getenv("DB_DSN")
	// if dsn == "" {
	// 	fmt.Print("Falha!")
	// }

	// String de conexão nativa

	// Efetuar a conexão com o banco MySQL
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		fmt.Println("Erro ao abrir conexão:", err)
		return nil
	}

	// Criação da tabela de produtos (caso não exista)
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS produtos (
		id INT AUTO_INCREMENT PRIMARY KEY,
		nome VARCHAR(100) NOT NULL,
		categoria VARCHAR(50) NOT NULL,
		valor DECIMAL(10,2) NOT NULL
	)`)

	// Caso ocorra alguma falha ao criar a tabela
	if err != nil {
		fmt.Println("Erro ao criar tabela:", err)
		return nil
	}

	// Se tudo estiver ok, teremos o retorno: Conexão efetuada com sucesso!
	fmt.Println("Conexão efetuada com sucesso!")
	return db
}

// Função Hello World
func helloWorld(w http.ResponseWriter, r *http.Request) {
	// Configurar o cabeçalho
	w.Header().Set("Content-Type", "application/json")

	// Retornar um JSON mensagem
	fmt.Fprint(w, `{"mensagem":"Hello World!"}`)
}

// Função responsável pelo cadastramento de um produto - DB
func cadastrarProdutoDB(db *sql.DB, produto *Produto) uint {
	// Query
	query := "INSERT INTO produtos (nome, categoria, valor) VALUES (?, ?, ?)"

	// Executar a query
	resultado, err := db.Exec(query, produto.Nome, produto.Categoria, produto.Valor)

	// Caso haja alguma falha ao executar a query
	if err != nil {
		return 0
	}

	// Caso a query seja executada corretamente
	id, _ := resultado.LastInsertId()
	return uint(id)
}

// Função responsável pela estrutura do endpoint de cadastro - EP
func cadastrarProdutoEP(db *sql.DB) http.HandlerFunc {
	// Retorno da função
	return func(w http.ResponseWriter, r *http.Request) {
		// Cabeçalho
		w.Header().Set("Content-Type", "application/json")

		// Objeto Produto
		var produto Produto

		// Extrair o JSON recebido
		if err := json.NewDecoder(r.Body).Decode(&produto); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			fmt.Fprint(w, `{"mensagem":"Falha ao converter o JSON"}`)
			return
		}

		// Executar a função responsável pelo cadastro de produto no banco MySQL
		produto.ID = cadastrarProdutoDB(db, &produto)

		// Retorno
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(produto)
	}
}

// Função responsável pela listagem de produtos - DB
func listarProdutosDB(db *sql.DB) []Produto {
	// Query
	query := "SELECT id, nome, categoria, valor FROM produtos"

	// Lista de produtos
	var produtos []Produto

	// Executar a query
	resultados, err := db.Query(query)

	// Caso haja alguma falha ao executar a query
	if err != nil {
		return produtos
	}

	// Caso a query seja executada corretamente
	for resultados.Next() {
		var produto Produto
		resultados.Scan(&produto.ID, &produto.Nome, &produto.Categoria, &produto.Valor)
		produtos = append(produtos, produto)
	}

	// Ao finalizar o laço de repetição
	if err := resultados.Err(); err != nil {
		return nil
	}

	// Retornar a lista de produtos
	return produtos
}

// Função responsável pela estrutura do endpoint de listagem - EP
func listarProdutosEP(db *sql.DB) http.HandlerFunc {
	// Retorno da função
	return func(w http.ResponseWriter, r *http.Request) {
		// Cabeçalho
		w.Header().Set("Content-Type", "application/json")

		// Obter a lista de produtos
		produtos := listarProdutosDB(db)

		// Retorno
		json.NewEncoder(w).Encode(produtos)
	}
}

// Função responsável por retornar um produto através do id - DB
func retornarProdutoViaIdDB(db *sql.DB, id uint) *Produto {
	// Query
	query := "SELECT id, nome, categoria, valor FROM produtos WHERE id = ?"

	// Criar objeto do tipo Produto
	var produto Produto

	// Executar a query
	err := db.QueryRow(query, id).Scan(&produto.ID, &produto.Nome, &produto.Categoria, &produto.Valor)

	// Caso haja alguma falha ao executar a query
	if err != nil {
		return nil
	}

	// Caso a query seja executada corretamente
	return &produto
}

// Função responsável pela estrutura do endpoint de retorno de um produto através do id - EP
func retornarProdutoViaIdEP(db *sql.DB) http.HandlerFunc {
	// Retorno
	return func(w http.ResponseWriter, r *http.Request) {
		// Cabeçalho
		w.Header().Set("Content-Type", "application/json")

		// Extrair o código do produto
		codigo := r.PathValue("codigo")

		// Converter o código para um tipo int
		id, err := strconv.Atoi(codigo)

		// Caso haja alguma falha na conversão
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			fmt.Fprintf(w, `{"mensagem":"Falha ao converter o código"}`)
			return
		}

		// Obter o produto através do id
		produto := retornarProdutoViaIdDB(db, uint(id))

		// Caso o produto não seja encontrado
		if produto == nil {
			w.WriteHeader(http.StatusNotFound)
			fmt.Fprintf(w, `{"mensagem":"Produto não encontrado"}`)
			return
		}

		// Retorna um objeto JSON
		json.NewEncoder(w).Encode(produto)
	}
}

// Função responsável por alterar os dados de um produto - DB
func alterarProdutoDB(db *sql.DB, produto *Produto) bool {
	// Query
	query := "UPDATE produtos SET nome = ?, categoria = ?, valor = ? WHERE id = ?"

	// Executar a query
	_, err := db.Exec(query, produto.Nome, produto.Categoria, produto.Valor, produto.ID)

	// Caso a query falhe
	if err != nil {
		return false
	}

	// Caso a query for executada com sucesso
	return true
}

// Função responsável pela estrutura do endpoint de alteração - EP
func alterarProdutoEP(db *sql.DB) http.HandlerFunc {
	// Retorno
	return func(w http.ResponseWriter, r *http.Request) {
		// Cabeçalho
		w.Header().Set("Content-Type", "application/json")

		// Extrair o código do produto
		codigo := r.PathValue("codigo")

		// Converter o código para um tipo int
		id, err := strconv.Atoi(codigo)

		// Caso haja alguma falha na conversão
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			fmt.Fprintf(w, `{"mensagem":"Falha ao converter o código"}`)
			return
		}

		// Verificar a existência do produto com determinado id
		produtoExistente := retornarProdutoViaIdDB(db, uint(id))

		// Caso o id não exista
		if produtoExistente == nil {
			w.WriteHeader(http.StatusBadRequest)
			fmt.Fprintf(w, `{"mensagem":"Código não encontrado"}`)
			return
		}

		// Validar a estrutura do body e atribuir no objeto produto
		var produto Produto
		if err := json.NewDecoder(r.Body).Decode(&produto); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			fmt.Fprintf(w, `{"mensagem":"Falha ao ler o objeto JSON"}`)
			return
		}

		// Dispor o id do produto
		produto.ID = uint(id)

		// Realizar a ação SQL
		retornoSituacao := alterarProdutoDB(db, &produto)

		// Condicional sobre a situação
		if retornoSituacao {
			json.NewEncoder(w).Encode(produto)
		} else {
			w.WriteHeader(http.StatusBadRequest)
			fmt.Fprintf(w, `{"mensagem":"Falha ao alterar o produto"}`)
			return
		}
	}
}

// Função responsável por remover um produto - DB
func removerProdutoDB(db *sql.DB, id uint) bool {
	// Query
	query := "DELETE FROM produtos WHERE id = ?"

	// Executar a query
	_, err := db.Exec(query, id)

	// Caso a query falhe
	if err != nil {
		return false
	}

	// Caso a query for executada com sucesso
	return true
}

// Função responsável pela estrutura do endpoint de remoção - EP
func removerProdutoEP(db *sql.DB) http.HandlerFunc {
	// Retorno
	return func(w http.ResponseWriter, r *http.Request) {
		// Cabeçalho
		w.Header().Set("Content-Type", "application/json")

		// Extrair o código do produto
		codigo := r.PathValue("codigo")

		// Converter o código para um tipo int
		id, err := strconv.Atoi(codigo)

		// Caso haja alguma falha na conversão
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			fmt.Fprintf(w, `{"mensagem":"Falha ao converter o código"}`)
			return
		}

		// Verificar a existência do produto com determinado id
		produtoExistente := retornarProdutoViaIdDB(db, uint(id))

		// Caso o id não exista
		if produtoExistente == nil {
			w.WriteHeader(http.StatusBadRequest)
			fmt.Fprintf(w, `{"mensagem":"Código não encontrado"}`)
			return
		}

		// Realizar a ação SQL
		retornoSituacao := removerProdutoDB(db, uint(id))

		// Condicional sobre a situação
		if retornoSituacao {
			fmt.Fprintf(w, `{"mensagem":"Produto removido com sucesso"}`)
			return
		} else {
			w.WriteHeader(http.StatusBadRequest)
			fmt.Fprintf(w, `{"mensagem":"Falha ao remover o produto"}`)
			return
		}
	}
}
