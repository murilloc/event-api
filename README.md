# Event API

API REST de eventos escrita em Go, com [Gin](https://github.com/gin-gonic/gin) e SQLite.

## Pré-requisitos

- Go 1.27 ou superior
- Um compilador C (`gcc`) com cgo habilitado, exigido pelo driver [go-sqlite3](https://github.com/mattn/go-sqlite3)
  - Debian/Ubuntu/WSL: `sudo apt install build-essential`
  - macOS: `xcode-select --install`

Para conferir se o cgo está habilitado (deve imprimir `1`):

```bash
go env CGO_ENABLED
```

## Como rodar

```bash
git clone https://github.com/murilloc/event-api.git
cd event-api
go mod download
go run .
```

A API sobe em `http://localhost:8080`.

Na primeira execução, o arquivo `api.db` é criado na pasta em que o comando foi executado, já com a tabela `events`. Esse arquivo é ignorado pelo Git. Para começar com o banco vazio, pare a API e apague o `api.db`.

Para gerar um binário em vez de usar `go run`:

```bash
go build -o event-api .
./event-api
```

## Endpoints

| Método   | Rota           | Descrição                  | Respostas         |
|----------|----------------|----------------------------|-------------------|
| `GET`    | `/events`      | Lista todos os eventos     | 200               |
| `GET`    | `/events/:id`  | Busca um evento pelo ID    | 200, 400, 404     |
| `POST`   | `/events`      | Cria um evento             | 201, 400          |
| `PUT`    | `/events/:id`  | Atualiza um evento         | 200, 400, 404     |
| `DELETE` | `/events/:id`  | Remove um evento           | 200, 400, 404     |

Erros inesperados de banco respondem 500. Um ID que não é número responde 400, e um evento que não existe responde 404.

O corpo de `POST` e `PUT` é um JSON com todos os campos abaixo obrigatórios:

```json
{
  "name": "Test Event",
  "description": "This is a sample event",
  "location": "Sample Location",
  "dateTime": "2026-12-21T13:53:00Z"
}
```

`dateTime` usa o formato RFC 3339. O `userId` não vem do corpo: no `POST` ele é fixado em `1`, e no `PUT` o valor original do evento é mantido.

## Testando

A pasta `api-test/` tem um arquivo `.http` para cada rota. Eles podem ser executados com a extensão [REST Client](https://marketplace.visualstudio.com/items?itemName=humao.rest-client) do VS Code ou pelo cliente HTTP das IDEs JetBrains.

Também dá para testar com `curl`:

```bash
# Criar
curl -X POST localhost:8080/events -H 'Content-Type: application/json' \
  -d '{"name":"Meu evento","description":"Descrição","location":"Local","dateTime":"2026-12-21T13:53:00Z"}'

# Listar
curl localhost:8080/events

# Buscar por ID
curl localhost:8080/events/1

# Atualizar
curl -X PUT localhost:8080/events/1 -H 'Content-Type: application/json' \
  -d '{"name":"Novo nome","description":"Descrição","location":"Local","dateTime":"2026-12-21T13:53:00Z"}'

# Remover
curl -X DELETE localhost:8080/events/1
```

## Estrutura

```
.
├── main.go       # inicializa o banco e o servidor
├── db/           # conexão com o SQLite e criação das tabelas
├── models/       # modelo Event e acesso ao banco
├── routes/       # registro das rotas e handlers HTTP
└── api-test/     # requisições .http para testar a API
```

## Próximos passos

O plano completo do projeto está em [`rest-api.png`](rest-api.png). Ainda faltam cadastro e login de usuários (`/signup` e `/login`, com JWT), restringir a edição e a remoção de eventos ao criador, e a inscrição em eventos (`/events/:id/register`).
