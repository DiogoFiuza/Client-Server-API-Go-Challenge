# Client-Server API with Context Timeouts - Go Challenge

Sistema cliente-servidor em Go que consulta a cotação do dólar, persiste em banco de dados SQLite e salva em arquivo, utilizando contexts com timeouts.

## 📋 Requisitos

- Go 1.21 ou superior
- SQLite3

## 🚀 Como Rodar o Projeto

### 1. Clone o repositório

```bash
git clone https://github.com/DiogoFiuza/Client-Server-API-with-context-timeouts---Go-Challenge.git
cd Client-Server-API-with-context-timeouts---Go-Challenge
```

### 2. Instale as dependências

```bash
go mod download
```

### 3. Crie a tabela no banco de dados (opcional)

O servidor cria a tabela automaticamente, mas se preferir criar manualmente:

```bash
cd server
sqlite3 database.db "CREATE TABLE IF NOT EXISTS cotacoes (
    id TEXT PRIMARY KEY,
    bid TEXT NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);"
```

### 4. Execute o servidor

Em um terminal, rode:

```bash
cd server
go run main.go
```

O servidor estará rodando em `http://localhost:8080`

### 5. Execute o cliente

Em outro terminal, rode:

```bash
cd client
go run main.go
```

O cliente fará a requisição, salvará a cotação em `cotacao.txt` e exibirá no console.

## 📁 Estrutura do Projeto

```
.
├── client/
│   ├── main.go          # Cliente HTTP
│   └── cotacao.txt      # Arquivo gerado com a cotação
├── server/
│   ├── main.go          # Servidor HTTP
│   └── database.db      # Banco SQLite (gerado automaticamente)
├── go.mod
├── go.sum
└── README.md
```

## 🔧 Funcionalidades

### Server (`:8080/cotacao`)

- ✅ Consome API de câmbio: `https://economia.awesomeapi.com.br/json/last/USD-BRL`
- ✅ Timeout de **200ms** para chamada da API
- ✅ Timeout de **10ms** para persistência no banco
- ✅ Registra cada cotação no SQLite com UUID
- ✅ Retorna apenas o campo "bid" para o cliente
- ✅ Logs de erro quando timeouts são excedidos

### Client

- ✅ Timeout de **300ms** para receber resposta do servidor
- ✅ Salva cotação em `cotacao.txt` no formato: `Dólar: {valor}`
- ✅ Logs de erro quando timeout é excedido

## 📊 Consultar Dados no Banco

Para visualizar as cotações salvas:

```bash
cd server
sqlite3 database.db "SELECT * FROM cotacoes ORDER BY created_at DESC LIMIT 10;"
```

Ou com formatação:

```bash
sqlite3 database.db -header -column "SELECT * FROM cotacoes ORDER BY created_at DESC LIMIT 10;"
```

## 🧪 Testando Timeouts

### Timeout da API (200ms)
Se a API demorar mais de 200ms, você verá no log do servidor:
```
Request failed: context deadline exceeded
```

### Timeout do Banco (10ms)
Se a inserção no banco demorar mais de 10ms:
```
Failed to insert into database: context deadline exceeded
```

### Timeout do Client (300ms)
Se o servidor não responder em 300ms:
```
Error: Request timed out when doing request
```

## 📦 Dependências

- `github.com/google/uuid` - Geração de UUIDs
- `github.com/mattn/go-sqlite3` - Driver SQLite3 para Go

## 🎯 Requisitos do Desafio

- [x] Client faz requisição HTTP para o server
- [x] Server consome API de câmbio USD-BRL
- [x] Context com timeout de 200ms para API
- [x] Context com timeout de 10ms para banco
- [x] Context com timeout de 300ms no client
- [x] Logs de erro quando timeouts são excedidos
- [x] Persistência em SQLite
- [x] Client salva em `cotacao.txt` no formato `Dólar: {valor}`
- [x] Endpoint `/cotacao` na porta `8080`

## 📝 Exemplo de Uso

**Saída do Client:**
```bash
$ go run main.go
# Arquivo cotacao.txt criado com: Dólar: 5.1765
```

**Saída do Server:**
```bash
$ go run main.go
# Servidor aguardando requisições em :8080
```

## 🐛 Troubleshooting

**Erro: "connection refused"**
- Certifique-se de que o servidor está rodando antes de executar o cliente

**Erro: "database is locked"**
- Feche outras conexões com o banco de dados

**Erro: "no such table: cotacoes"**
- Execute o comando de criação da tabela manualmente

## 📄 Licença

Este projeto foi desenvolvido como parte de um desafio educacional.
