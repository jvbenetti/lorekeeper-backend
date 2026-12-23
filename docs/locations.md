# Locais (`/api/v1/locations`)

Gerencia locais do mundo (Cidades, Dungeons, Casas, Castelos e Locais Históricos), com suporte a **hierarquia de sub-áreas** (`parent_id`) e vínculos many-to-many com entidades habitantes e itens escondidos.

## Enum Permitido (`LocationType`)
- `CITY` | `DUNGEON` | `HOUSE` | `CASTLE` | `HISTORIC`

## Visão Geral dos Endpoints

| Método | Rota | Acesso | Descrição |
| --- | --- | --- | --- |
| `GET` | `/api/v1/locations` | Público | Lista resumos dos locais com filtros opcionais. |
| `GET` | `/api/v1/locations/:id` | Público | Retorna detalhes completos, `sub_areas`, `entities`, `hidden_items` e `entity_drops` agregados. |
| `POST` | `/api/v1/locations` | Admin (`role == "ADMIN"`) | Cria um novo local (opcionalmente vinculado a `parent_id`). |
| `PUT` | `/api/v1/locations/:id` | Admin (`role == "ADMIN"`) | Atualiza parcial ou completamente um local. |
| `DELETE` | `/api/v1/locations/:id` | Admin (`role == "ADMIN"`) | Remove (soft-delete) um local. |
| `POST` | `/api/v1/locations/:id/entities/:entity_id` | Admin (`role == "ADMIN"`) | Vincula uma entidade existente ao local. |
| `DELETE` | `/api/v1/locations/:id/entities/:entity_id` | Admin (`role == "ADMIN"`) | Remove o vínculo da entidade com o local. |
| `POST` | `/api/v1/locations/:id/items/:item_id` | Admin (`role == "ADMIN"`) | Esconde/vincula um item existente no local. |
| `DELETE` | `/api/v1/locations/:id/items/:item_id` | Admin (`role == "ADMIN"`) | Remove o vínculo do item escondido no local. |

---

## 1. Listar Locais

### `GET /api/v1/locations`

#### Query Params Opcionais

| Param | Tipo | Regras | Descrição |
| --- | --- | --- | --- |
| `type` | `LocationType` | `CITY` \| `DUNGEON` \| `HOUSE` \| `CASTLE` \| `HISTORIC` | Filtra por tipo de local. |
| `search` | `string` | Máximo `100` caracteres | Busca case-insensitive (`ILIKE`) no nome. |

#### Exemplo de Request
```bash
curl -X GET "http://localhost:8080/api/v1/locations?type=DUNGEON&search=catacumbas"
```

#### Resposta de Sucesso — `200 OK`
```json
[
  {
    "id": 4,
    "name": "Catacumbas dos Reis Esquecidos",
    "type": "DUNGEON"
  }
]
```

---

## 2. Buscar Local por ID

### `GET /api/v1/locations/:id`

Além dos dados do local, a API agrega automaticamente:
- `sub_areas`: locais filhos onde `parent_id == id`.
- `entities`: entidades vinculadas a este local.
- `hidden_items`: itens escondidos diretamente neste local.
- `entity_drops`: lista deduplicada de todos os drops das entidades presentes neste local.

#### Resposta de Sucesso — `200 OK`
```json
{
  "id": 1,
  "name": "Lamúria",
  "type": "CITY",
  "lore": "A cidade manchada pelas sombras do passado.",
  "image_url": "https://url-do-supabase.com/lamuria.png",
  "sub_areas": [
    { "id": 4, "name": "Catacumbas dos Reis Esquecidos", "type": "DUNGEON" }
  ],
  "entities": [],
  "hidden_items": [],
  "entity_drops": []
}
```

#### Possíveis Erros
- `400 Bad Request`: `{ "error": "ID deve ser um número válido" }`
- `404 Not Found`: `{ "error": "Local não encontrado" }`

---

## 3. Criar Local (Admin)

### `POST /api/v1/locations`

Requer `Authorization: Bearer <adminToken>`.

#### Campos do Body (JSON)

| Campo | Tipo | Obrigatório | Regras de Validação |
| --- | --- | --- | --- |
| `name` | `string` | Sim | Não pode ser vazio; máximo `255` caracteres. |
| `type` | `LocationType` | Sim | `CITY` \| `DUNGEON` \| `HOUSE` \| `CASTLE` \| `HISTORIC`. |
| `lore` | `string` | Não | Máximo `50.000` caracteres. |
| `image_url` | `string` | Não | URL `http`/`https` válida; máximo `500` caracteres. |
| `parent_id` | `number \| null` | Não | Deve ser um ID positivo de um local existente no banco. |

#### Exemplo de Request
```bash
curl -X POST http://localhost:8080/api/v1/locations \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <adminToken>" \
  -d '{
    "name": "Catacumbas dos Reis Esquecidos",
    "type": "DUNGEON",
    "lore": "Túneis labirínticos sob Lamúria.",
    "image_url": "https://url-do-supabase.com/catacumbas.png",
    "parent_id": 1
  }'
```

#### Possíveis Erros
- `400 Bad Request`: campos inválidos ou `parent_id` inexistente (`Local pai (parent_id) não encontrado`).
- `401 Unauthorized`: token ausente/inválido.
- `403 Forbidden`: `{ "error": "Acesso restrito a administradores" }`.

---

## 4. Atualizar Local (Admin)

### `PUT /api/v1/locations/:id`

Requer `Authorization: Bearer <adminToken>`. Aceita atualização parcial ou completa.
- Enviar `"parent_id": null` desvincula o local do local pai.
- Enviar `parent_id` igual ao próprio `:id` retorna `400 Bad Request` (`Um local não pode ser sub-área de si mesmo`).

- **Sucesso (`200 OK`):** retorna o local atualizado.
- **Erros:** `400`, `401`, `403`, `404` (`Local não encontrado`).

---

## 5. Deletar Local (Admin)

### `DELETE /api/v1/locations/:id`

Requer `Authorization: Bearer <adminToken>`.

- **Sucesso (`200 OK`):** `{ "message": "Local removido com sucesso" }`
- **Erros:** `400`, `401`, `403`, `404` (`Local não encontrado`).

---

## 6. Vínculos de Entidades e Itens no Local (Admin)

Todas exigem `Authorization: Bearer <adminToken>` e não recebem body.

| Operação | Endpoint | Sucesso (`200 OK`) |
| --- | --- | --- |
| Vincular Entidade | `POST /api/v1/locations/:id/entities/:entity_id` | `{ "message": "Entidade vinculada ao local com sucesso" }` |
| Remover Entidade | `DELETE /api/v1/locations/:id/entities/:entity_id` | `{ "message": "Entidade removida do local com sucesso" }` |
| Esconder Item | `POST /api/v1/locations/:id/items/:item_id` | `{ "message": "Item escondido no local com sucesso" }` |
| Remover Item | `DELETE /api/v1/locations/:id/items/:item_id` | `{ "message": "Item removido do local com sucesso" }` |

#### Possíveis Erros nos Vínculos
- `400 Bad Request`: IDs não numéricos ou `<= 0`.
- `401 Unauthorized` / `403 Forbidden`.
- `404 Not Found`: `{ "error": "Local ou entidade não encontrado" }` ou `{ "error": "Local ou item não encontrado" }`.
