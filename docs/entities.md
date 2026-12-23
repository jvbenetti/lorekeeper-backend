# Entidades (`/api/v1/entities`)

Gerencia Monstros, NPCs, Deuses e Semideuses do compêndio, incluindo ficha de combate (`stats` em `JSONB`) e vínculos many-to-many com itens de drop (`entity_drops`).

## Enum Permitido (`EntityType`)
- `MONSTER` | `NPC` | `GOD` | `DEMIGOD`

## Visão Geral dos Endpoints

| Método | Rota | Acesso | Descrição |
| --- | --- | --- | --- |
| `GET` | `/api/v1/entities` | Público | Lista resumos das entidades com filtros opcionais. |
| `GET` | `/api/v1/entities/:id` | Público | Retorna detalhes completos, habitats (`locations`) e `drops`. |
| `POST` | `/api/v1/entities` | Admin (`role == "ADMIN"`) | Cria uma nova entidade. |
| `PUT` | `/api/v1/entities/:id` | Admin (`role == "ADMIN"`) | Atualiza parcial ou completamente uma entidade. |
| `DELETE` | `/api/v1/entities/:id` | Admin (`role == "ADMIN"`) | Remove (soft-delete) uma entidade. |
| `POST` | `/api/v1/entities/:id/drops/:item_id` | Admin (`role == "ADMIN"`) | Vincula um item existente aos drops da entidade. |
| `DELETE` | `/api/v1/entities/:id/drops/:item_id` | Admin (`role == "ADMIN"`) | Remove o vínculo do item dos drops (sem deletar o item). |

---

## 1. Listar Entidades

### `GET /api/v1/entities`

#### Query Params Opcionais

| Param | Tipo | Regras | Descrição |
| --- | --- | --- | --- |
| `type` | `EntityType` | `MONSTER` \| `NPC` \| `GOD` \| `DEMIGOD` | Filtra por tipo de entidade. |
| `search` | `string` | Máximo `100` caracteres | Busca case-insensitive (`ILIKE`) no nome. |

#### Exemplo de Request
```bash
curl -X GET "http://localhost:8080/api/v1/entities?type=MONSTER&search=goblin"
```

#### Resposta de Sucesso — `200 OK`
```json
[
  {
    "id": 1,
    "name": "Goblin Saqueador",
    "type": "MONSTER"
  }
]
```

---

## 2. Buscar Entidade por ID

### `GET /api/v1/entities/:id`

#### Exemplo de Request
```bash
curl -X GET http://localhost:8080/api/v1/entities/1
```

#### Resposta de Sucesso — `200 OK`
```json
{
  "id": 1,
  "name": "Senhor da Podridão",
  "type": "MONSTER",
  "lore": "Um antigo necromante de Lamúria que transcendeu a morte.",
  "image_url": "https://url-do-supabase.com/lich-podridao.png",
  "stats": {
    "armor_class": 17,
    "hit_points": "135 (18d8 + 54)",
    "speed": "9 m.",
    "attributes": { "STR": 11, "DEX": 16, "CON": 16, "INT": 20, "WIS": 14, "CHA": 16 },
    "saving_throws": ["CON +9", "INT +11", "WIS +8"],
    "skills": ["Arcana +11", "History +11", "Perception +8"],
    "challenge_rating": "21 (33,000 XP)",
    "actions": [
      {
        "name": "Toque Paralisante",
        "type": "Melee Spell Attack",
        "hit": "+12",
        "reach": "2 m.",
        "damage": "10 (3d6) cold damage",
        "effect": "Alvo deve passar em CON DC 18 ou ficar paralisado por 1 minuto."
      }
    ]
  },
  "locations": [
    { "id": 4, "name": "Catacumbas dos Reis Esquecidos", "type": "DUNGEON" }
  ],
  "drops": [
    { "id": 2, "name": "Lâmina Sugadora de Almas", "type": "WEAPON" }
  ]
}
```

#### Possíveis Erros
- `400 Bad Request`: `{ "error": "ID deve ser um número válido" }`
- `404 Not Found`: `{ "error": "Entidade não encontrada" }`

---

## 3. Criar Entidade (Admin)

### `POST /api/v1/entities`

Requer `Authorization: Bearer <adminToken>`.

#### Campos do Body (JSON)

| Campo | Tipo | Obrigatório | Regras de Validação |
| --- | --- | --- | --- |
| `name` | `string` | Sim | Não pode ser vazio; máximo `255` caracteres. |
| `type` | `EntityType` | Sim | `MONSTER` \| `NPC` \| `GOD` \| `DEMIGOD`. |
| `lore` | `string` | Não | Máximo `50.000` caracteres. |
| `image_url` | `string` | Não | URL `http`/`https` válida; máximo `500` caracteres. |
| `stats` | `MonsterStats \| null` | Não | Validado de forma estrita (campos desconhecidos retornam `400`). |

#### Exemplo de Request
```bash
curl -X POST http://localhost:8080/api/v1/entities \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <adminToken>" \
  -d '{
    "name": "Guardião do Trono",
    "type": "MONSTER",
    "lore": "Criado apenas pelo Mestre autenticado.",
    "image_url": "https://url-do-supabase.com/guardiao.png",
    "stats": {
      "armor_class": 18,
      "hit_points": "95 (10d10 + 40)",
      "speed": "9 m."
    }
  }'
```

#### Resposta de Sucesso — `201 Created`
Retorna a entidade criada.

#### Possíveis Erros
- `400 Bad Request`: validação de `name`, `type`, `lore`, `image_url` ou `stats` inválido.
- `401 Unauthorized`: token ausente/inválido.
- `403 Forbidden`: `{ "error": "Acesso restrito a administradores" }`.

---

## 4. Atualizar Entidade (Admin)

### `PUT /api/v1/entities/:id`

Requer `Authorization: Bearer <adminToken>`. Aceita atualização parcial ou completa dos campos `name`, `type`, `lore`, `image_url` e `stats`.

- **Sucesso (`200 OK`):** retorna a entidade atualizada.
- **Erros:** `400`, `401`, `403`, `404` (`Entidade não encontrada`).

---

## 5. Deletar Entidade (Admin)

### `DELETE /api/v1/entities/:id`

Requer `Authorization: Bearer <adminToken>`.

- **Sucesso (`200 OK`):** `{ "message": "Entidade removida com sucesso" }`
- **Erros:** `400`, `401`, `403`, `404` (`Entidade não encontrada`).

---

## 6. Gerenciar Drops da Entidade (Admin)

### Adicionar Drop — `POST /api/v1/entities/:id/drops/:item_id`
- Sem body. Requer `Authorization: Bearer <adminToken>`.
- **Sucesso (`200 OK`):** `{ "message": "Item adicionado aos drops do monstro com sucesso" }`
- **Erros:** `400` (IDs inválidos), `401`, `403`, `404` (`Entidade ou item não encontrado`).

### Remover Drop — `DELETE /api/v1/entities/:id/drops/:item_id`
- Sem body. Requer `Authorization: Bearer <adminToken>`. Remove apenas o vínculo (mantém o item no banco).
- **Sucesso (`200 OK`):** `{ "message": "Item removido dos drops da entidade com sucesso" }`
- **Erros:** `400`, `401`, `403`, `404` (`Entidade ou item não encontrado`).
