# Autenticação & Contas (`/api/v1/auth`)

Gerencia o cadastro de jogadores, login com e-mail e senha (hash `bcrypt`), emissão de **JWT stateless (`HS256`)** e consulta do perfil autenticado.

## Visão Geral dos Endpoints

| Método | Rota | Acesso | Rate Limit | Descrição |
| --- | --- | --- | --- | --- |
| `POST` | `/api/v1/auth/register` | Público | `5 req/min` (burst `5`) | Cria nova conta com papel `PLAYER` e retorna JWT. |
| `POST` | `/api/v1/auth/login` | Público | `5 req/min` (burst `5`) | Autentica conta existente (`PLAYER` ou `ADMIN`) e retorna JWT. |
| `GET` | `/api/v1/auth/me` | Autenticado | Geral (`10 req/s`) | Retorna os dados do usuário autenticado via JWT. |

---

## Estrutura do JWT Stateless

- **Algoritmo:** `HS256`
- **Expiração padrão:** `168h` (7 dias — `604800` segundos), configurável via `JWT_ACCESS_TTL`.
- **Issuer (`iss`):** `lorekeeper-api`
- **Claims incluídos no payload:**
```json
{
  "user_id": 1,
  "email": "elara@lorekeeper.dev",
  "role": "PLAYER",
  "iss": "lorekeeper-api",
  "sub": "1",
  "iat": 1798065600,
  "nbf": 1798065600,
  "exp": 1798670400
}
```

### Papéis (`role`)
- **`PLAYER`**: papel padrão atribuído a qualquer conta criada via `POST /api/v1/auth/register`. Pode ler o compêndio público e gerenciar suas próprias fichas em `/api/v1/characters`.
- **`ADMIN`**: conta de Mestre (Dungeon Master), criada automaticamente no startup via variáveis `ADMIN_EMAIL` e `ADMIN_PASSWORD`. Tem acesso irrestrito às rotas de escrita do compêndio (`/entities`, `/locations`, `/items`) e visualização/edição de todas as fichas.

---

## 1. Cadastrar Usuário (Jogador)

### `POST /api/v1/auth/register`

Cria uma nova conta no sistema com `role: "PLAYER"` (o papel nunca é aceito do body) e já devolve o JWT pronto para uso.

#### Body (JSON)

| Campo | Tipo | Obrigatório | Regras de Validação |
| --- | --- | --- | --- |
| `name` | `string` | Sim | Não pode ser vazio após `trim`; máximo `255` caracteres. |
| `email` | `string` | Sim | Formato de e-mail válido; normalizado para minúsculas; único no banco; máximo `255` caracteres. |
| `password` | `string` | Sim | Mínimo `6` caracteres e máximo `72` bytes (limite do `bcrypt`). |

#### Exemplo de Request
```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Elara Moonwhisper",
    "email": "elara@lorekeeper.dev",
    "password": "password123"
  }'
```

#### Resposta de Sucesso — `201 Created`
```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "token_type": "Bearer",
  "expires_in": 604800,
  "user": {
    "id": 1,
    "name": "Elara Moonwhisper",
    "email": "elara@lorekeeper.dev",
    "role": "PLAYER"
  }
}
```

#### Possíveis Erros

| Status | Motivo | Exemplo de Body |
| --- | --- | --- |
| `400 Bad Request` | JSON inválido, nome vazio, e-mail inválido ou senha fora dos limites | `{ "error": "A senha deve ter no mínimo 6 caracteres" }` |
| `409 Conflict` | E-mail já cadastrado | `{ "error": "Este e-mail já está em uso" }` |
| `429 Too Many Requests` | Excedeu `5 req/min` por IP | `{ "error": "Muitas tentativas de autenticação. Aguarde um momento e tente novamente." }` |
| `500 Internal Server Error` | Falha interna ou `JWT_SECRET` ausente | `{ "error": "Erro ao registrar usuário" }` |

---

## 2. Login

### `POST /api/v1/auth/login`

Autentica um usuário (`PLAYER` ou `ADMIN`) validando o hash `bcrypt` da senha e retorna o JWT stateless.

#### Body (JSON)

| Campo | Tipo | Obrigatório | Regras de Validação |
| --- | --- | --- | --- |
| `email` | `string` | Sim | Normalizado para minúsculas e sem espaços nas pontas. |
| `password` | `string` | Sim | Não pode ser vazio. |

#### Exemplo de Request
```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "elara@lorekeeper.dev",
    "password": "password123"
  }'
```

#### Resposta de Sucesso — `200 OK`
```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "token_type": "Bearer",
  "expires_in": 604800,
  "user": {
    "id": 1,
    "name": "Elara Moonwhisper",
    "email": "elara@lorekeeper.dev",
    "role": "PLAYER"
  }
}
```

#### Possíveis Erros

| Status | Motivo | Exemplo de Body |
| --- | --- | --- |
| `400 Bad Request` | JSON malformado ou `email`/`password` ausentes | `{ "error": "E-mail e senha são obrigatórios" }` |
| `401 Unauthorized` | E-mail inexistente ou senha incorreta | `{ "error": "E-mail ou senha inválidos" }` |
| `429 Too Many Requests` | Excedeu `5 req/min` por IP | `{ "error": "Muitas tentativas de autenticação. Aguarde um momento e tente novamente." }` |
| `500 Internal Server Error` | Falha interna no servidor | `{ "error": "Erro ao autenticar usuário" }` |

---

## 3. Perfil do Usuário Autenticado

### `GET /api/v1/auth/me`

Extrai o `user_id` do token JWT validado pelo `AuthMiddleware` e retorna os dados atualizados da conta no banco de dados.

#### Headers Obrigatórios
```http
Authorization: Bearer <token>
```

#### Exemplo de Request
```bash
curl -X GET http://localhost:8080/api/v1/auth/me \
  -H "Authorization: Bearer <token>"
```

#### Resposta de Sucesso — `200 OK`
```json
{
  "id": 1,
  "name": "Elara Moonwhisper",
  "email": "elara@lorekeeper.dev",
  "role": "PLAYER"
}
```

#### Possíveis Erros

| Status | Motivo | Exemplo de Body |
| --- | --- | --- |
| `401 Unauthorized` | Token ausente, malformado, expirado, assinatura inválida ou usuário removido | `{ "error": "Token inválido, ausente ou expirado" }` |
| `500 Internal Server Error` | Falha ao consultar banco de dados | `{ "error": "Erro ao buscar dados do usuário" }` |

---

## Boas Práticas de Integração no Frontend

1. **Armazenamento do Token:** após `register` ou `login`, guarde `token` e envie `Authorization: Bearer <token>` em todas as chamadas autenticadas.
2. **Hidratação de Sessão:** ao carregar a aplicação, chame `GET /api/v1/auth/me` para validar se o token ainda está ativo e obter o `role` atualizado (`PLAYER` ou `ADMIN`) antes de exibir botões administrativos.
3. **Logout no Cliente:** como o JWT é stateless, o logout consiste em remover o token armazenado no cliente e limpar o estado do usuário.
4. **Tratamento de `401` e `403`:**
   - `401 Unauthorized`: redirecione para a tela de login (sessão expirada/inválida).
   - `403 Forbidden`: mantenha o usuário logado e exiba mensagem de permissão insuficiente (ex.: jogador tentando editar compêndio ou acessar ficha privada de outro jogador).
