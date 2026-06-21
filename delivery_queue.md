# Fila de Entrega de Livros

Sistema para envio e entrega automática de livros ao KOReader.

---

## Fluxo

```
Você envia POST /queue com o arquivo
    ↓
Servidor armazena na tabela delivery_queue
    ↓
KOReader abre → GET /queue/pending (automático na inicialização)
    ↓
KOReader baixa cada livro → GET /books/{id}/download
    ↓
Livro salvo no storage do dispositivo (permanente)
    ↓
KOReader confirma → DELETE /queue/{id}
```

O download é invisível ao usuário. Após confirmado, o livro fica no dispositivo e nunca mais é buscado no servidor.

---

## Rotas

Todas as rotas exigem autenticação via headers:
```
x-auth-user: username
x-auth-key: password
```

### POST /queue
Envia um livro para a fila. Aceita `multipart/form-data` com o campo `file`.

```bash
curl -X POST https://seu-servidor/queue \
  -H "x-auth-user: joao" \
  -H "x-auth-key: senha" \
  -F "file=@livro.epub"
```

Resposta `201 Created`:
```json
{ "id": 42 }
```

---

### GET /queue/pending
Retorna lista de livros pendentes para o usuário autenticado.

Resposta `200 OK`:
```json
[
  { "id": 42, "filename": "livro.epub" },
  { "id": 43, "filename": "outro.pdf" }
]
```

---

### GET /books/{id}/download
Faz o download do arquivo. Retorna o binário com headers:
```
Content-Type: application/octet-stream
Content-Disposition: attachment; filename="livro.epub"
```

---

### DELETE /queue/{id}
Confirma a entrega. Remove o registro do banco.

Resposta `200 OK`.

---

## Implementação

| Arquivo | Responsabilidade |
|---|---|
| `internal/domain/delivery.go` | Struct `Delivery` |
| `internal/repository/delivery_repo.go` | Queries SQL |
| `internal/api/handler_delivery.go` | Handlers HTTP |
| `internal/api/router.go` | Registro das rotas |

### Decisões técnicas

**Multipart em vez de base64**
Base64 infla o tamanho em ~33%. Com `multipart/form-data` e `io.ReadAll`, o arquivo tráfega em binário puro. O limite de upload está em 32MB — ajuste `maxUploadSize` em `handler_delivery.go` se necessário.

**`BuscarPendentes` não retorna o conteúdo**
O GET `/queue/pending` retorna só `id` e `filename`. O binário só trafega no `/books/{id}/download`. Evita carregar todos os arquivos em memória de uma vez.

**`MarcarComoEntregue` usa DELETE**
Remove o registro em vez de atualizar `delivered = TRUE`. Mantém a tabela pequena — livros entregues não têm mais utilidade no banco.

**Isolamento por `user_id`**
Toda query filtra por `user_id` extraído do contexto de autenticação. Um usuário nunca acessa livros de outro.
