# Lorekeeper API — Documentação Técnica (v1)

Documentação detalhada de todos os endpoints, regras de autenticação, autorização (RBAC), validações e exemplos de requisições da API **Lorekeeper Backend** (Go + Echo + GORM + PostgreSQL/Supabase).

> **Fonte de contrato para o Frontend:** o arquivo [API_CONTRACT.md](../API_CONTRACT.md) na raiz mantém o resumo rápido e todas as interfaces TypeScript sincronizadas.

---

## Sumário dos Módulos

| Módulo | Documento | Descrição |
| --- | --- | --- |
| **Autenticação & Contas** | [auth.md](./auth.md) | Cadastro de jogadores (`register`), `login`, perfil autenticado (`me`), JWT stateless e RBAC (`PLAYER` vs `ADMIN`). |
| **Fichas de Personagem (D&D 5e)** | [characters.md](./characters.md) | CRUD completo de fichas de personagem, proteção Anti-IDOR, ficha inicial automática e referência das 10 seções de `sheet_data`. |
| **Entidades (Bestiário & NPCs)** | [entities.md](./entities.md) | CRUD de Monstros, NPCs, Deuses e Semideuses + gerenciamento de drops (`entity_drops`). |
| **Locais (Mapa & Hierarquia)** | [locations.md](./locations.md) | CRUD de Cidades, Dungeons, Castelos, Casas e Locais Históricos + sub-áreas (`parent_id`), habitantes e itens escondidos. |
| **Itens (Equipamentos & Artefatos)** | [items.md](./items.md) | CRUD de Armas, Armaduras, Artefatos e Poções + filtros por tipo, nome e raridade. |

---

## Configuração Base

- **Base URL (Local):** `http://localhost:8080/api/v1`
- **Base URL (Produção):** `https://lorekeeper-backend-production.up.railway.app/api/v1`
- **Content-Type:** `application/json`
- **Limite de Payload (Body Limit):** `1MB` por requisição.

### Health Check

#### `GET /health`
- **Acesso:** Público (fora do prefixo `/api/v1`)
- **Resposta `200 OK`:**
```json
{
  "status": "online",
  "world": "lorekeeper api"
}
```

---

## Autenticação & Autorização (RBAC)

A API utiliza **JWT stateless assinado com `HS256`**, enviado no header HTTP:

```http
Authorization: Bearer <token>
```

### Níveis de Acesso

| Nível | Middleware | Quem pode acessar | Erro quando bloqueado |
| --- | --- | --- | --- |
| **Público** | — | Qualquer cliente (sem token) | — |
| **Autenticado** | `AuthMiddleware` | `PLAYER` e `ADMIN` com JWT válido | `401 Unauthorized` |
| **Admin** | `AuthMiddleware` + `AdminOnlyMiddleware` | Apenas contas com `role == "ADMIN"` | `401 Unauthorized` (sem token) ou `403 Forbidden` (se `PLAYER`) |

### Matriz de Permissões por Recurso

| Recurso | Leitura (`GET`) | Escrita (`POST` / `PUT` / `DELETE`) |
| --- | --- | --- |
| `/auth/register`, `/auth/login` | — | Público (Rate Limited) |
| `/auth/me` | Autenticado (`PLAYER` / `ADMIN`) | — |
| `/characters` | Autenticado (dono, `is_public`, ou `ADMIN`) | Autenticado (apenas dono ou `ADMIN`) |
| `/entities`, `/locations`, `/items` | Público | Apenas `ADMIN` |

---

## Rate Limiting

| Escopo | Limite Sustentado | Burst | Janela de Expiração | Resposta ao Exceder |
| --- | --- | --- | --- | --- |
| Geral (`/api/v1/*`) | `10 req/s` por IP | `30` | `3 min` | `429 Too Many Requests` |
| Auth (`POST /auth/register`, `POST /auth/login`) | `5 req/min` por IP | `5` | `5 min` | `429 Too Many Requests` |

---

## Formato Padrão de Respostas

### Erro (`400`, `401`, `403`, `404`, `409`, `429`, `500`)
```json
{
  "error": "Mensagem descritiva do erro"
}
```

### Mensagem de Confirmação (`200 OK` em deletes e vínculos)
```json
{
  "message": "Operação realizada com sucesso"
}
```

### Tabela de Códigos HTTP Comuns

| Status | Significado na API |
| --- | --- |
| `200 OK` | Consulta, atualização, remoção ou vínculo concluído com sucesso. |
| `201 Created` | Novo recurso (usuário, personagem, entidade, local ou item) criado com sucesso. |
| `400 Bad Request` | JSON malformado, campo obrigatório ausente, formato inválido ou campo desconhecido em JSONB (`stats`, `properties`, `sheet_data`). |
| `401 Unauthorized` | Credenciais incorretas no login ou JWT ausente, inválido ou expirado. |
| `403 Forbidden` | Usuário autenticado sem permissão (`PLAYER` em rota `ADMIN`, ou tentativa de acessar/alterar personagem privado de outro usuário). |
| `404 Not Found` | Recurso com o `:id` informado não encontrado. |
| `409 Conflict` | Conflito de unicidade (ex.: e-mail já cadastrado no `/auth/register`). |
| `429 Too Many Requests` | Limite de requisições por IP excedido. |
| `500 Internal Server Error` | Erro interno inesperado no servidor ou banco de dados. |

---

## Variáveis de Ambiente do Servidor

| Variável | Obrigatória | Padrão | Descrição |
| --- | --- | --- | --- |
| `DATABASE_URL` | Sim | — | String de conexão PostgreSQL (Supabase). |
| `JWT_SECRET` | Sim | — | Segredo `HS256` para assinatura de tokens (recomendado mínimo 32 caracteres). |
| `JWT_ACCESS_TTL` | Não | `168h` (7 dias) | Tempo de expiração do JWT (formato Go `time.Duration`, ex.: `24h`, `168h`). |
| `ADMIN_EMAIL` | Não | — | E-mail da conta `ADMIN` criada/garantida automaticamente no startup (seed). |
| `ADMIN_PASSWORD` | Não | — | Senha inicial da conta `ADMIN` criada no seed (armazenada com `bcrypt`). |
| `ADMIN_NAME` | Não | `Dungeon Master` | Nome de exibição da conta `ADMIN` criada no seed. |
| `PORT` | Não | `8080` | Porta HTTP do servidor. |
| `APP_ENV` | Não | — | Quando `development`, ativa logs SQL detalhados do GORM. |
