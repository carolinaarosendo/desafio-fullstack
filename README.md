# Desafio Fullstack – Mini Kanban (React + Go)

Mini Kanban de tarefas com três colunas fixas (**A Fazer**, **Em Progresso** e **Concluídas**), desenvolvido como desafio técnico para a Veritas Consultoria Empresarial.

## Funcionalidades

- Criar tarefas com título (obrigatório) e descrição (opcional)
- Editar título e descrição
- Mover tarefas entre colunas por **drag and drop** ou pelas setas ← →
- Excluir tarefas (com confirmação)
- Feedback visual de carregamento e de erro (com opção de tentar novamente)
- Persistência dos dados em arquivo JSON
- Testes automatizados da API

## Estrutura

```
/backend    → API REST em Go
  main.go          rotas, CORS e inicialização
  handlers.go      endpoints de /tasks
  models.go        modelo Task e validações
  store.go         armazenamento em memória + arquivo JSON
  handlers_test.go testes da API
/frontend   → Aplicação React (Vite + TypeScript)
  src/api          chamadas à API
  src/hooks        estado e ações do Kanban (useTasks)
  src/components   TaskForm, Column e TaskCard
  src/types        tipos compartilhados
/docs       → User Flow e Fluxo de Dados
```

## Como rodar

### Pré-requisitos
- Go 1.22 ou superior
- Node.js 20 ou superior

### Backend
```bash
cd backend
go run .
```
A API sobe em `http://localhost:8080`.

Para rodar os testes:
```bash
cd backend
go test ./...
```

Variáveis opcionais:

| Variável | Padrão | Descrição |
|---|---|---|
| `PORT` | `8080` | Porta da API |
| `ALLOWED_ORIGIN` | `http://localhost:5173` | Origem liberada no CORS |
| `DATA_FILE` | `data/tasks.json` | Arquivo onde as tarefas são salvas |

### Frontend
Em outro terminal:
```bash
cd frontend
npm install
npm run dev
```
Acesse `http://localhost:5173`. Para apontar para outra API, defina `VITE_API_URL`.

## API

| Método | Rota | Descrição | Respostas |
|---|---|---|---|
| GET | `/tasks` | Lista as tarefas | 200 |
| POST | `/tasks` | Cria uma tarefa | 201, 400 |
| PUT | `/tasks/{id}` | Atualiza título, descrição e status | 200, 400, 404 |
| DELETE | `/tasks/{id}` | Exclui uma tarefa | 204, 404 |
| GET | `/health` | Verifica se a API está no ar | 200 |

Exemplo de corpo para POST/PUT:
```json
{ "title": "Estudar Go", "description": "Opcional", "status": "todo" }
```
Status válidos: `todo`, `in_progress`, `done`. Erros retornam `{ "error": "mensagem" }`.

## Documentação

- [User Flow](docs/user-flow.png): principais ações do usuário
- [Fluxo de Dados](docs/data-flow.png): interação entre frontend, API e persistência

## Decisões técnicas

- **Go só com a biblioteca padrão (`net/http`)**: o roteador do Go 1.22 já aceita método e parâmetro na rota (`PUT /tasks/{id}`), então não foi preciso nenhum framework externo.
- **Camada de armazenamento separada (`store.go`)**: os handlers não sabem como os dados são guardados, o que facilita trocar o JSON por um banco de dados no futuro.
- **`sync.RWMutex` no armazenamento**: evita problemas quando várias requisições chegam ao mesmo tempo.
- **Validação no backend**: título obrigatório (espaços