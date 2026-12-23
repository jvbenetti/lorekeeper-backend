# Itens (`/api/v1/items`)

Gerencia Armas, Armaduras, Artefatos e Poções do compêndio, com atributos dinâmicos tipados em `properties` (`JSONB`) e relacionamento reverso com locais onde estão escondidos (`locations`) e monstros que os dropam (`dropped_by`).

## Enum Permitido (`ItemType`)
- `WEAPON` | `ARMOR` | `ARTIFACT` | `POTION`

## Visão Geral dos Endpoints

| Método | Rota | Acesso | Descrição |
| --- | --- | --- | --- |
| `GET` | `/api/v1/items` | Público | Lista resumos dos itens com filtros por tipo, nome e raridade. |
| `GET` | `/api/v1/items/:id` | Público | Retorna detalhes completos, `locations` e `dropped_by`. |
| `POST` | `/api/v1/items` | Admin (`role == "ADMIN"`) | Cria um novo item. |
| `PUT` | `/api/v1/items/:id` | Admin (`role == "ADMIN"`) | Atualiza parcial ou completamente um item. |
| `DELETE` | `/api/v1/items/:id` | Admin (`role == "ADMIN"`) | Remove (soft-delete) um item. |

---

## 1. Listar Itens

### `GET /api/v1/items`

#### Query Params Opcionais

| Param | Tipo | Regras | Descrição |
| --- | --- | --- | --- |
| `type` | `ItemType` | `WEAPON` \| `ARMOR` \| `ARTIFACT` \| `POTION` | Filtra por categoria do item. |
| `search` | `string` | Máximo `100` caracteres | Busca case-insensitive (`ILIKE`) no nome. |
| `rarity` | `string` | Máximo `100` caracteres | Filtra pelo campo `properties.rarity` (ex.: `Legendary`, `Rare`). |

#### Exemplo de Request
```bash
curl -X GET "http://localhost:8080/api/v1/items?type=WEAPON&search=lâmina&rarity=Legendary"
```

#### Resposta de Sucesso — `200 OK`
```json
[
  {
    "id": 2,
    "name": "Lâmina Sugadora de Almas",
    "type": "WEAPON"
  }
]
```

---

## 2. Buscar Item por ID

### `GET /api/v1/items/:id`

#### Resposta de Sucesso — `200 OK`
```json
{
  "id": 2,
  "name": "Lâmina Sugadora de Almas",
  "type": "WEAPON",
  "lore": "Forjada no coração do abismo, esta espada negra pulsa com luz arroxeada.",
  "image_url": "https://url-do-supabase.com/espada-negra.png",
  "properties": {
    "weapon_type": "Martial Melee Weapon",
    "subtype": "Longsword",
    "rarity": "Legendary",
    "attunement_required": true,
    "damage": "1d8 (1d10 versatile)",
    "damage_type": "Slashing",
    "weight": "3 lb.",
    "magic_bonus": "+3",
    "special_effects": [
      {
        "name": "Sede de Sangue",
        "description": "Ao atingir um crítico, recupera HP igual à metade do dano necrótico causado."
      }
    ],
    "curse": "Desvantagem em testes de resistência contra magias de controle mental."
  },
  "locations": [
    { "id": 4, "name": "Catacumbas dos Reis Esquecidos", "type": "DUNGEON" }
  ],
  "dropped_by": [
    { "id": 2, "name": "Senhor da Podridão", "type": "MONSTER" }
  ]
}
```

#### Possíveis Erros
- `400 Bad Request`: `{ "error": "ID deve ser um número válido" }`
- `404 Not Found`: `{ "error": "Item não encontrado" }`

---

## 3. Criar Item (Admin)

### `POST /api/v1/items`

Requer `Authorization: Bearer <adminToken>`.

#### Campos do Body (JSON)

| Campo | Tipo | Obrigatório | Regras de Validação |
| --- | --- | --- | --- |
| `name` | `string` | Sim | Não pode ser vazio; máximo `255` caracteres. |
| `type` | `ItemType` | Sim | `WEAPON` \| `ARMOR` \| `ARTIFACT` \| `POTION`. |
| `lore` | `string` | Não | Máximo `50.000` caracteres. |
| `image_url` | `string` | Não | URL `http`/`https` válida; máximo `500` caracteres. |
| `properties` | `ItemProperties \| null` | Não | Validado de forma estrita (`weight` deve ser `string`, ex.: `"2.5 lb."`). |

#### Exemplo de Request
```bash
curl -X POST http://localhost:8080/api/v1/items \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <adminToken>" \
  -d '{
    "name": "Espada Enferrujada",
    "type": "WEAPON",
    "lore": "Uma lâmina esquecida pelo tempo, ainda letal.",
    "image_url": "https://url-do-supabase.com/espada.png",
    "properties": {
      "damage": "1d6",
      "damage_type": "Slashing",
      "weight": "2.5 lb."
    }
  }'
```

#### Possíveis Erros
- `400 Bad Request`: validação de `name`, `type`, `lore`, `image_url` ou `properties` inválido.
- `401 Unauthorized`: token ausente/inválido.
- `403 Forbidden`: `{ "error": "Acesso restrito a administradores" }`.

---

## 4. Atualizar Item (Admin)

### `PUT /api/v1/items/:id`

Requer `Authorization: Bearer <adminToken>`. Aceita atualização parcial ou completa dos campos `name`, `type`, `lore`, `image_url` e `properties`.

- **Sucesso (`200 OK`):** retorna o item atualizado.
- **Erros:** `400`, `401`, `403`, `404` (`Item não encontrado`).

---

## 5. Deletar Item (Admin)

### `DELETE /api/v1/items/:id`

Requer `Authorization: Bearer <adminToken>`.

- **Sucesso (`200 OK`):** `{ "message": "Item removido com sucesso" }`
- **Erros:** `400`, `401`, `403`, `404` (`Item não encontrado`).
