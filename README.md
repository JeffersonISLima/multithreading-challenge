# Desafio Multithreading - Corrida de APIs de CEP

Sistema em Go que busca dados de endereço a partir de um CEP consultando **duas APIs simultaneamente** e exibe o resultado da mais rápida, descartando a outra.

## APIs Consultadas

| API        | URL                                              |
|------------|--------------------------------------------------|
| BrasilAPI  | `https://brasilapi.com.br/api/cep/v1/{cep}`      |
| ViaCEP     | `http://viacep.com.br/ws/{cep}/json/`            |

## Pré-requisitos

- [Go](https://go.dev/dl/) 1.21 ou superior
- Conexão com a internet

## Como Executar

Clone o repositório e entre no diretório do projeto:

```bash
git clone <url-do-repositorio>
cd multithreading-challenge
```

Execute passando o CEP como argumento:

```bash
go run main.go <CEP>
```

## Exemplos

**CEP válido:**

```bash
$ go run main.go 01310100

API vencedora: BrasilAPI
CEP:           01310-100
Logradouro:    Avenida Paulista
Bairro:        Bela Vista
Cidade:        São Paulo
Estado:        SP
```

**Timeout (nenhuma API respondeu em 1 segundo):**

```bash
$ go run main.go 99999999

Erro: timeout - nenhuma API respondeu dentro de 1 segundo.
```

**Sem argumento:**

```bash
$ go run main.go

Uso: go run main.go <CEP>
Exemplo: go run main.go 01310100
```

## Compilar e Executar o Binário

```bash
go build -o cep-race .
./cep-race 01310100
```

## Conceitos Aplicados

### Goroutines
Cada requisição HTTP é lançada em uma goroutine separada via `go fetchBrasilAPI(...)` e `go fetchViaCEP(...)`, permitindo execução paralela sem bloqueio da goroutine principal.

### Channel com Buffer
O canal `ch := make(chan Result, 2)` possui buffer de tamanho 2. Isso garante que a goroutine perdedora — que termina após o `select` já ter encerrado — consiga enviar seu resultado no canal sem bloquear, permitindo que o garbage collector a colete normalmente.

### Select (Race Condition)
O `select` aguarda o primeiro evento entre:
- `case result := <-ch` — recebimento do resultado da API mais rápida
- `case <-time.After(1 * time.Second)` — estouro do timeout de 1 segundo

Apenas um dos casos é executado; o outro é descartado automaticamente pelo runtime do Go.

### Timeout com `time.After`
`time.After(1 * time.Second)` retorna um canal que recebe um valor após 1 segundo. Usado no `select`, impede que o programa espere indefinidamente quando as APIs estão lentas ou indisponíveis.
