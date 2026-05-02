# Desafio API Rest com Go — DIO.me

## O que é esse projeto?

Esse projeto é um desafio do curso de Go na DIO.me. O objetivo foi criar uma **API Rest simples** que guarda dados de clientes na memória, usando os quatro verbos HTTP principais: GET, POST, PUT e DELETE.

## O que aprendi

- Como criar um servidor HTTP em Go com o pacote `net/http`
- Como usar o **gorilla/mux** para criar rotas
- Como receber e responder JSON
- Como adicionar logs simples com o pacote `log`

## Como o código funciona

Criei uma struct `Cliente` com três campos: ID, Nome e Telefone. Os clientes ficam guardados em um slice na memória (não tem banco de dados, tudo some quando o servidor para).

Cada rota chama uma função diferente:

| Método | Rota            | O que faz                  |
|--------|-----------------|----------------------------|
| GET    | /clientes       | Lista todos os clientes    |
| POST   | /clientes       | Cria um novo cliente       |
| PUT    | /clientes/{id}  | Atualiza um cliente        |
| DELETE | /clientes/{id}  | Remove um cliente          |

## Como rodar

**1. Instalar a dependência:**
```bash
go get -u github.com/gorilla/mux
```

**2. Rodar o servidor:**
```bash
go run apirest.go
```

Vai aparecer no terminal:
```
[API] 2026/05/02 18:12:35 Servidor iniciado na porta 8080
```

## Como testar no PowerShell

### POST — criar clientes
```powershell
$body = '{"id":"1", "nome":"Joao", "telefone":"11999999999"}'
curl -X POST http://localhost:8080/clientes -H "Content-Type: application/json" -d $body

$body = '{"id":"2", "nome":"Maria", "telefone":"11888888888"}'
curl -X POST http://localhost:8080/clientes -H "Content-Type: application/json" -d $body
```

### GET — listar clientes
```powershell
curl http://localhost:8080/clientes
```

Resposta:
```json
[
  {"id":"1","nome":"Joao","telefone":"11999999999"},
  {"id":"2","nome":"Maria","telefone":"11888888888"}
]
```

### PUT — atualizar um cliente
```powershell
$body = '{"nome":"Joao Silva", "telefone":"11777777777"}'
curl -X PUT http://localhost:8080/clientes/1 -H "Content-Type: application/json" -d $body
```

### DELETE — remover um cliente
```powershell
curl -X DELETE http://localhost:8080/clientes/2
```

## Logs no terminal

A cada requisição o servidor mostra o que está acontecendo:
```
[API] 2026/05/02 18:13:10 POST /clientes - cliente criado: Joao
[API] 2026/05/02 18:13:11 POST /clientes - cliente criado: Maria
[API] 2026/05/02 18:13:12 GET /clientes - listando 2 clientes
[API] 2026/05/02 18:13:13 DELETE /clientes/2 - cliente removido
```
