# Fichas de Personagem D&D 5e (`/api/v1/characters`)

Gerencia o CRUD completo de fichas de personagem de D&D 5e em estrutura híbrida (colunas relacionais indexadas + `sheet_data` em `JSONB` estritamente tipado), com proteção **Anti-IDOR** em todas as operações.

> Todas as rotas de `/characters` exigem o header `Authorization: Bearer <token>` (`AuthMiddleware`).

## Visão Geral dos Endpoints

| Método | Rota | Quem Pode Acessar | Descrição |
| --- | --- | --- | --- |
| `POST` | `/api/v1/characters` | Qualquer usuário autenticado | Cria personagem vinculado ao `user_id` do JWT. |
| `GET` | `/api/v1/characters` | Dono (ou `ADMIN` com `?all=true`) | Lista resumos dos personagens (sem o bloco `sheet_data`). |
| `GET` | `/api/v1/characters/:id` | Dono, `is_public == true` ou `ADMIN` | Retorna a ficha completa (incluindo `sheet_data`). |
| `PUT` | `/api/v1/characters/:id` | Apenas Dono ou `ADMIN` | Atualiza parcialmente ou completamente a ficha. |
| `DELETE` | `/api/v1/characters/:id` | Apenas Dono ou `ADMIN` | Remove definitivamente a ficha do banco. |

---

## Regras de Segurança (Anti-IDOR)

- **Criação (`POST`):** o `user_id` é sempre extraído do token JWT (`AuthMiddleware`). Qualquer `user_id` enviado no body JSON é ignorado.
- **Listagem (`GET /characters`):** contas `PLAYER` sempre recebem apenas seus próprios personagens — mesmo se enviarem `?all=true`. Apenas `ADMIN` com `?all=true` recebe todos os personagens cadastrados.
- **Leitura por ID (`GET /characters/:id`):** liberada apenas se `character.user_id == authUserID`, `character.is_public == true` ou `role == "ADMIN"`. Caso contrário, retorna `403 Forbidden`.
- **Edição e Exclusão (`PUT` / `DELETE`):** liberadas apenas se `character.user_id == authUserID` ou `role == "ADMIN"` (mesmo que `is_public == true`, outros jogadores não podem editar ou deletar). Caso contrário, retorna `403 Forbidden`.

---

## 1. Criar Personagem

### `POST /api/v1/characters`

Cria uma nova ficha de personagem vinculada ao usuário autenticado.

#### Campos do Body (JSON)

| Campo | Tipo | Obrigatório | Padrão | Validações |
| --- | --- | --- | --- | --- |
| `name` | `string` | Sim | — | Não pode ser vazio; máximo `255` caracteres. |
| `class` | `string` | Não | `""` | Máximo `100` caracteres. |
| `subclass` | `string` | Não | `""` | Máximo `100` caracteres. |
| `race` | `string` | Não | `""` | Máximo `100` caracteres. |
| `level` | `number` | Não | `1` | Inteiro entre `1` e `20`. |
| `avatar_url` | `string` | Não | `""` | URL `http`/`https` válida; máximo `500` caracteres. |
| `is_public` | `boolean` | Não | `false` | Se `true`, outros jogadores autenticados podem visualizar a ficha (`GET`). |
| `sheet_data` | `CharacterSheetData \| null` | Não | Ficha inicial D&D 5e | Validado estritamente (campos desconhecidos retornam `400`). |

#### Ficha Inicial Automática
Se `sheet_data` for omitido ou enviado como `null` no `POST /characters`, o backend inicializa automaticamente uma ficha D&D 5e pronta para renderização no frontend:
- `size: "Medium"`, `creature_type: "Humanoid"`
- `attributes`: todos com `10` (`STR`, `DEX`, `CON`, `INT`, `WIS`, `CHA`)
- `proficiency_bonus`: calculado automaticamente a partir de `level` (`2` para nv. 1–4, `3` para 5–8, `4` para 9–12, `5` para 13–16, `6` para 17–20)
- `armor_class: 10`, `speed: "30 ft."`, `speeds: { "walk": "30 ft." }`
- `max_hp: 10`, `current_hp: 10`, `hit_dice_total: level`, `hit_die_type: "d8"`
- `passive_perception: 10`, `passive_investigation: 10`, `passive_insight: 10`
- `carrying_capacity_lb: 150`, `attunement_slots_max: 3`

#### Exemplo de Request (Criação Rápida)
```bash
curl -X POST http://localhost:8080/api/v1/characters \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <token>" \
  -d '{
    "name": "Kaelen, o Andarilho",
    "class": "Ranger",
    "race": "Human",
    "level": 1,
    "is_public": false
  }'
```

#### Resposta de Sucesso — `201 Created`
```json
{
  "id": 1,
  "user_id": 1,
  "name": "Kaelen, o Andarilho",
  "class": "Ranger",
  "subclass": "",
  "race": "Human",
  "level": 1,
  "avatar_url": "",
  "is_public": false,
  "sheet_data": {
    "size": "Medium",
    "creature_type": "Humanoid",
    "xp": 0,
    "inspiration": false,
    "attributes": { "STR": 10, "DEX": 10, "CON": 10, "INT": 10, "WIS": 10, "CHA": 10 },
    "armor_class": 10,
    "speed": "30 ft.",
    "speeds": { "walk": "30 ft." },
    "proficiency_bonus": 2,
    "max_hp": 10,
    "current_hp": 10,
    "hit_dice_total": 1,
    "hit_die_type": "d8",
    "passive_perception": 10,
    "passive_investigation": 10,
    "passive_insight": 10,
    "carrying_capacity_lb": 150,
    "attunement_slots_max": 3
  },
  "created_at": "2026-12-23T19:00:00Z",
  "updated_at": "2026-12-23T19:00:00Z"
}
```

#### Possíveis Erros

| Status | Motivo | Exemplo de Body |
| --- | --- | --- |
| `400 Bad Request` | Nome vazio, `level` fora de `1..20`, `avatar_url` inválida, campo desconhecido em `sheet_data` ou limite D&D violado | `{ "error": "O campo 'exhaustion' deve estar entre 0 e 6" }` |
| `401 Unauthorized` | Token ausente ou inválido | `{ "error": "Token inválido, ausente ou expirado" }` |
| `500 Internal Server Error` | Falha ao persistir no banco | `{ "error": "Erro ao salvar personagem" }` |

---

## 2. Listar Personagens

### `GET /api/v1/characters`

Retorna a lista enxuta (`CharacterSummaryResponse[]`, sem o payload pesado de `sheet_data`) ordenada por `updated_at DESC`. Sempre retorna `[]` quando vazia.

#### Query Params Opcionais

| Param | Tipo | Efeito |
| --- | --- | --- |
| `all` | `boolean` (`true`) | Quando `role == "ADMIN"` e `?all=true`, lista todos os personagens de todos os usuários. Ignorado para contas `PLAYER`. |

#### Exemplo de Request
```bash
curl -X GET "http://localhost:8080/api/v1/characters" \
  -H "Authorization: Bearer <token>"
```

#### Resposta de Sucesso — `200 OK`
```json
[
  {
    "id": 1,
    "user_id": 1,
    "name": "Lyra Valen",
    "class": "Wizard",
    "subclass": "School of Evocation",
    "race": "Elf",
    "level": 5,
    "avatar_url": "https://cdn.example.com/lyra.png",
    "is_public": false,
    "created_at": "2026-12-23T19:00:00Z",
    "updated_at": "2026-12-23T19:15:00Z"
  }
]
```

---

## 3. Buscar Ficha Completa por ID

### `GET /api/v1/characters/:id`

Retorna todos os campos do personagem, incluindo o objeto completo `sheet_data`.

#### Path Params
- `id` (`number`): ID inteiro positivo do personagem.

#### Exemplo de Request
```bash
curl -X GET http://localhost:8080/api/v1/characters/1 \
  -H "Authorization: Bearer <token>"
```

#### Possíveis Erros

| Status | Motivo | Exemplo de Body |
| --- | --- | --- |
| `400 Bad Request` | `:id` não numérico ou `<= 0` | `{ "error": "ID deve ser um número válido" }` |
| `401 Unauthorized` | Token ausente ou inválido | `{ "error": "Token inválido, ausente ou expirado" }` |
| `403 Forbidden` | Personagem privado de outro usuário (e chamador não é `ADMIN`) | `{ "error": "Você não tem permissão para visualizar este personagem" }` |
| `404 Not Found` | Personagem não existe | `{ "error": "Personagem não encontrado" }` |

---

## 4. Atualizar Ficha de Personagem

### `PUT /api/v1/characters/:id`

Suporta atualização parcial ou completa. Campos omitidos não são alterados. Quando `sheet_data` é enviado, substitui o conteúdo de `sheet_data` após validação estrita. O campo `user_id` nunca pode ser alterado.

#### Exemplo de Request
```bash
curl -X PUT http://localhost:8080/api/v1/characters/1 \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <token>" \
  -d '{
    "level": 6,
    "is_public": true
  }'
```

#### Resposta de Sucesso — `200 OK`
Retorna o objeto `CharacterResponse` atualizado.

#### Possíveis Erros

| Status | Motivo | Exemplo de Body |
| --- | --- | --- |
| `400 Bad Request` | ID inválido ou qualquer campo fora das regras de validação | `{ "error": "O campo 'level' deve estar entre 1 e 20" }` |
| `401 Unauthorized` | Token ausente ou inválido | `{ "error": "Token inválido, ausente ou expirado" }` |
| `403 Forbidden` | Usuário não é o dono nem `ADMIN` | `{ "error": "Você não tem permissão para editar este personagem" }` |
| `404 Not Found` | Personagem não existe | `{ "error": "Personagem não encontrado" }` |

---

## 5. Deletar Personagem

### `DELETE /api/v1/characters/:id`

Remove o personagem do banco de dados.

#### Exemplo de Request
```bash
curl -X DELETE http://localhost:8080/api/v1/characters/1 \
  -H "Authorization: Bearer <token>"
```

#### Resposta de Sucesso — `200 OK`
```json
{
  "message": "Personagem removido com sucesso"
}
```

#### Possíveis Erros
- `400 Bad Request` (`ID deve ser um número válido`)
- `401 Unauthorized` (`Token inválido, ausente ou expirado`)
- `403 Forbidden` (`Você não tem permissão para remover este personagem`)
- `404 Not Found` (`Personagem não encontrado`)

---

## Estrutura Completa de `sheet_data` (Guia para Abas no Frontend)

O objeto `sheet_data` foi desenhado em **10 blocos lógicos** para facilitar a divisão em abas/seções na tela da ficha:

| Seção / Aba Sugerida | Campos em `sheet_data` |
| --- | --- |
| **1. Identidade & Multiclasse** | `player_name`, `subrace`, `background`, `alignment`, `size`, `creature_type`, `faith`, `lifestyle`, `xp`, `inspiration`, `multiclass[]` (`class`, `subclass`, `level`, `hit_die_type`) |
| **2. Atributos Base** | `attributes` (`STR`, `DEX`, `CON`, `INT`, `WIS`, `CHA`) |
| **3. Testes de Resistência** | `saving_throws` (`STR..CHA` com `proficient`, `misc_bonus`, `advantage_note`), `saving_throw_notes` |
| **4. Perícias (18 Skills)** | `skills` (`acrobatics`, `animal_handling`, `arcana`, `athletics`, `deception`, `history`, `insight`, `intimidation`, `investigation`, `medicine`, `nature`, `perception`, `performance`, `persuasion`, `religion`, `sleight_of_hand`, `stealth`, `survival` — cada uma com `proficient`, `half_proficient`, `expertise`, `misc_bonus`) |
| **5. Combate, Defesas & Vitalidade** | `armor_class`, `armor_class_formula`, `initiative_bonus`, `speed`, `speeds` (`walk`, `fly`, `swim`, `climb`, `burrow`, `hover`), `proficiency_bonus`, `max_hp`, `current_hp`, `temp_hp`, `hit_dice_total`, `hit_dice_used`, `hit_die_type`, `hit_dice_pools[]`, `death_saves` (`successes`, `failures`), `exhaustion` (`0..6`), `passive_perception`, `passive_investigation`, `passive_insight`, `senses[]`, `damage_resistances[]`, `damage_immunities[]`, `damage_vulnerabilities[]`, `condition_immunities[]`, `conditions[]`, `concentrating_on`, `combat_resources[]` (`name`, `current`, `max`, `reset_on`, `notes`) |
| **6. Ataques & Ações Especiais** | `attacks[]` (`name`, `action_type`, `ability`, `proficient`, `attack_bonus`, `range`, `damage`, `damage_type`, `save_dc`, `properties`, `notes`) e `special_actions[]` (`name`, `action_type`, `description`, `uses_max`, `uses_current`, `reset_on`) |
| **7. Magias / Grimório** | `spellcasting` (`spellcasting_class`, `spellcasting_ability`, `spell_save_dc`, `spell_attack_bonus`, `max_prepared_spells`, `spell_slots` `"1"`..`"9"` com `total`/`used`, `pact_magic`, `cantrips[]`, `spells[]` com `level`, `school`, `casting_time`, `range`, `components`, `material_components`, `duration`, `ritual`, `concentration`, `prepared`, `always_prepared`, `source`, `description`, `higher_levels`) |
| **8. Equipamento, Carga & Tesouro** | `currency` (`cp`, `sp`, `ep`, `gp`, `pp`), `carrying_capacity_lb`, `attunement_slots_max`, `treasure`, `inventory[]` (`name`, `category`, `rarity`, `quantity`, `weight`, `value`, `container`, `equipped`, `requires_attunement`, `attuned`, `charges_max`, `charges_current`, `description`) |
| **9. Características & Proficiências** | `background_feature`, `racial_traits[]`, `class_features[]`, `feats[]` (com `name`, `source`, `level_gained`, `description`, `uses_max`, `uses_current`, `reset_on`), `armor_proficiencies[]`, `weapon_proficiencies[]`, `tool_proficiencies[]`, `other_proficiencies[]`, `languages[]` |
| **10. Roleplay, Companheiros & Diário** | `personality_traits`, `ideals`, `bonds`, `flaws`, `appearance` (`age`, `gender`, `pronouns`, `height`, `weight`, `eyes`, `skin`, `hair`, `distinguishing_marks`), `backstory`, `organization_name`, `organization_symbol_url`, `allies_and_organizations`, `companions[]`, `quests[]`, `session_notes[]` (`title`, `date`, `content`), `notes` |

### Validações Semânticas de `sheet_data`
- Qualquer campo desconhecido fora do schema retorna `400 Bad Request` (`O formato da ficha (sheet_data) está incorreto`).
- `exhaustion`: inteiro entre `0` e `6`.
- `death_saves.successes` e `death_saves.failures`: inteiros entre `0` e `3`.
- `attunement_slots_max` e `carrying_capacity_lb`: não podem ser negativos.
- `organization_symbol_url`: quando preenchida, deve ser URL `http`/`https` válida de até `500` caracteres.
- `multiclass[].level`: inteiro entre `1` e `20`.
- `spellcasting.spells[].level`: inteiro entre `0` (truques) e `9`.
- `spellcasting.pact_magic`: `slot_level` entre `0` e `9`; `total` e `used` `>= 0`.

> Para um exemplo completo de JSON preenchido com todas as seções, consulte [test/character.http](../test/character.http) e as tipagens TypeScript em [API_CONTRACT.md](../API_CONTRACT.md).
