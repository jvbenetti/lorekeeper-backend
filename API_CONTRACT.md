# Lorekeeper API Contract (v1)

> **REGRA PARA OS AGENTES:**
> - **Backend Agent:** Sempre que criar/alterar uma rota, struct de response ou enum em Go, atualize este arquivo imediatamente.
> - **Frontend Agent:** Use este arquivo como única fonte de verdade para chamadas HTTP (`fetch`/axios) e tipagens TypeScript. Nunca invente endpoints que não estejam listados aqui.

## Base Configuration
- **Local Base URL:** `http://localhost:8080/api/v1`
- **Health Check URL:** `GET http://localhost:8080/health` (Público) -> `{ "status": "online", "world": "lorekeeper api" }`
- **Auth Header (Rotas Autenticadas 🔐 e Admin 🔒):** `Authorization: Bearer <token>`
- **Formato Padrão de Erro (`400`, `401`, `403`, `404`, `409`, `429`, `500`):** `{ "error": "string" }`
- **Formato Padrão de Mensagem (`200` em ações/deletes):** `{ "message": "string" }`
- **Proteções & Limites Globais:**
    - **Body Limit:** `1MB` máximo por requisição.
    - **Rate Limiting Geral (`/api/v1/*`):** `10 req/s` (burst de `30`) por IP -> retorna `429 Too Many Requests`.
    - **Rate Limiting Auth (`POST /api/v1/auth/register`, `POST /api/v1/auth/login`):** `5 req/min` (burst de `5`) por IP -> retorna `429 Too Many Requests`.
    - **Autorização por Papel (RBAC):**
        - Rotas **Autenticadas 🔐** exigem JWT Bearer válido (`AuthMiddleware`). Token inválido/ausente/expirado retorna `401 Unauthorized`.
        - Rotas **Admin 🔒** exigem `role === "ADMIN"` (`AdminOnlyMiddleware`). Contas `PLAYER` recebem `403 Forbidden` (`{ "error": "Acesso restrito a administradores" }`).
    - **Validações de Campos:**
        - `name`: Obrigatório na criação, não pode ser vazio, máximo `255` caracteres.
        - `image_url` / `avatar_url`: Opcional, mas quando enviado deve ser uma URL `http`/`https` válida de no máximo `500` caracteres.
        - `lore`: Opcional, máximo `50.000` caracteres.
        - `stats`, `properties` e `sheet_data`: Validados de forma estrita (campos desconhecidos fora do schema retornam `400 Bad Request`).
        - `search` / `rarity` (Query Params): Máximo `100` caracteres.

---

## 1. Enums Permitidos
- **UserRole:** `PLAYER` | `ADMIN`
- **LocationType:** `CITY` | `DUNGEON` | `HOUSE` | `CASTLE` | `HISTORIC`
- **EntityType:** `MONSTER` | `NPC` | `GOD` | `DEMIGOD`
- **ItemType:** `WEAPON` | `ARMOR` | `ARTIFACT` | `POTION`

---

## 2. Endpoints

### Auth
- **POST `/auth/register`** (Público - Rate Limited `5 req/min`)
    - Request: `{ "name": "string", "email": "string", "password": "string" }` (`email` único, `password` mínimo 6 caracteres e máximo 72 bytes)
    - Cria conta com `role: "PLAYER"` e retorna JWT stateless (`HS256`, expiração padrão `7d` / `168h`, configurável via `JWT_ACCESS_TTL`).
    - Response `201 Created`: `AuthResponse`
    - Response `400 Bad Request`: `{ "error": "string" }`
    - Response `409 Conflict`: `{ "error": "Este e-mail já está em uso" }`
    - Response `429 Too Many Requests`: `{ "error": "Muitas tentativas de autenticação. Aguarde um momento e tente novamente." }`
- **POST `/auth/login`** (Público - Rate Limited `5 req/min`)
    - Request: `{ "email": "string", "password": "string" }`
    - Valida e-mail e senha (bcrypt) e retorna JWT stateless (`HS256`, expiração padrão `7d` / `168h`).
    - Response `200 OK`: `AuthResponse`
    - Response `400 Bad Request`: `{ "error": "E-mail e senha são obrigatórios" }`
    - Response `401 Unauthorized`: `{ "error": "E-mail ou senha inválidos" }`
    - Response `429 Too Many Requests`: `{ "error": "Muitas tentativas de autenticação. Aguarde um momento e tente novamente." }`
- **GET `/auth/me`** (Autenticado 🔐)
    - Extrai `user_id` do JWT Bearer e retorna os dados da conta autenticada.
    - Response `200 OK`: `UserResponse`
    - Response `401 Unauthorized`: `{ "error": "Token inválido, ausente ou expirado" }`

### Characters (Fichas de Personagem D&D 5e)
- **POST `/characters`** (Autenticado 🔐)
    - Request: `{ "name": "string", "class"?: "string", "subclass"?: "string", "race"?: "string", "level"?: number, "avatar_url"?: "string", "is_public"?: boolean, "sheet_data"?: CharacterSheetData | null }`
    - `user_id` é sempre obtido do contexto JWT (nunca do body). `level` padrão é `1` (permitido `1` a `20`). `class`, `subclass` e `race` têm máximo de `100` caracteres.
    - Quando `sheet_data` é omitido (ou `null`) na criação, o backend inicializa automaticamente uma ficha D&D 5e padrão com atributos `10`, bônus de proficiência calculado pelo `level`, `armor_class: 10`, `speed: "30 ft."`, `size: "Medium"`, `attunement_slots_max: 3` e percepções passivas `10`.
    - Validações de `sheet_data`: campos desconhecidos retornam `400 Bad Request`; `exhaustion` (`0..6`), `death_saves` (`0..3`), `multiclass[].level` (`1..20`), `spellcasting.spells[].level` (`0..9`), `organization_symbol_url` (URL `http`/`https` válida até `500` caracteres).
    - Response `201 Created`: `CharacterResponse`
- **GET `/characters`** (Autenticado 🔐)
    - Query Params Opcionais: `?all=true` (apenas para `role === "ADMIN"` — retorna todos os personagens cadastrados; para `PLAYER`, retorna sempre apenas os próprios personagens)
    - Response `200 OK`: `CharacterSummaryResponse[]` (retorna `[]` quando vazio)
- **GET `/characters/:id`** (Autenticado 🔐)
    - Permite acesso apenas ao dono (`character.user_id === authUserID`), se `is_public === true` ou se `role === "ADMIN"`. Caso contrário, retorna `403 Forbidden`.
    - Response `200 OK`: `CharacterResponse` (`403 Forbidden` ou `404 Not Found`)
- **PUT `/characters/:id`** (Autenticado 🔐)
    - Request (Atualização Parcial ou Completa): `{ "name"?: "string", "class"?: "string", "subclass"?: "string", "race"?: "string", "level"?: number, "avatar_url"?: "string", "is_public"?: boolean, "sheet_data"?: CharacterSheetData | null }`
    - Permite edição apenas ao dono (`character.user_id === authUserID`) ou `role === "ADMIN"`. Caso contrário, retorna `403 Forbidden`.
    - Response `200 OK`: `CharacterResponse` (`403 Forbidden` ou `404 Not Found`)
- **DELETE `/characters/:id`** (Autenticado 🔐)
    - Permite exclusão apenas ao dono (`character.user_id === authUserID`) ou `role === "ADMIN"`. Caso contrário, retorna `403 Forbidden`.
    - Response `200 OK`: `{ "message": "Personagem removido com sucesso" }` (`403 Forbidden` ou `404 Not Found`)

### Entities (Monstros, NPCs, Deuses, Semideuses)
- **GET `/entities`** (Público)
    - Query Params Opcionais: `?type=EntityType&search=texto`
    - Response `200 OK`: `MinimalResource[]` (retorna `[]` quando vazio)
- **GET `/entities/:id`** (Público)
    - Response `200 OK`: `EntityResponse`
- **POST `/entities`** (Admin 🔒)
    - Request: `{ "name": "string", "type": "EntityType", "lore": "string", "image_url": "string", "stats": MonsterStats }`
    - Response `201 Created`: Entidade criada
- **PUT `/entities/:id`** (Admin 🔒)
    - Request (Atualização Parcial ou Completa): `{ "name"?: "string", "type"?: "EntityType", "lore"?: "string", "image_url"?: "string", "stats"?: MonsterStats }`
    - Response `200 OK`: Entidade atualizada (`404 Not Found` se não existir)
- **DELETE `/entities/:id`** (Admin 🔒)
    - Response `200 OK`: `{ "message": "Entidade removida com sucesso" }` (`404 Not Found` se não existir)
- **POST `/entities/:id/drops/:item_id`** (Admin 🔒)
    - Vincula um item existente aos drops da entidade. Sem body.
    - Response `200 OK`: `{ "message": "Item adicionado aos drops do monstro com sucesso" }` (`404 Not Found` se entidade ou item não existir)
- **DELETE `/entities/:id/drops/:item_id`** (Admin 🔒)
    - Remove o vínculo de um item dos drops da entidade (sem deletar o item do banco). Sem body.
    - Response `200 OK`: `{ "message": "Item removido dos drops da entidade com sucesso" }` (`404 Not Found` se entidade ou item não existir)

### Locations (Cidades, Dungeons, Castelos, etc.)
- **GET `/locations`** (Público)
    - Query Params Opcionais: `?type=LocationType&search=texto`
    - Response `200 OK`: `MinimalResource[]` (retorna `[]` quando vazio)
- **GET `/locations/:id`** (Público)
    - Response `200 OK`: `LocationResponse`
- **POST `/locations`** (Admin 🔒)
    - Request: `{ "name": "string", "type": "LocationType", "lore": "string", "image_url": "string", "parent_id"?: number | null }`
    - Response `201 Created`: Local criado
- **PUT `/locations/:id`** (Admin 🔒)
    - Request (Atualização Parcial ou Completa): `{ "name"?: "string", "type"?: "LocationType", "lore"?: "string", "image_url"?: "string", "parent_id"?: number | null }`
    - Response `200 OK`: Local atualizado (`404 Not Found` se não existir)
- **DELETE `/locations/:id`** (Admin 🔒)
    - Response `200 OK`: `{ "message": "Local removido com sucesso" }` (`404 Not Found` se não existir)
- **POST `/locations/:id/entities/:entity_id`** (Admin 🔒)
    - Vincula uma entidade existente ao local. Sem body.
    - Response `200 OK`: `{ "message": "Entidade vinculada ao local com sucesso" }` (`404 Not Found` se local ou entidade não existir)
- **DELETE `/locations/:id/entities/:entity_id`** (Admin 🔒)
    - Remove o vínculo da entidade com o local (sem deletar a entidade do banco). Sem body.
    - Response `200 OK`: `{ "message": "Entidade removida do local com sucesso" }` (`404 Not Found` se local ou entidade não existir)
- **POST `/locations/:id/items/:item_id`** (Admin 🔒)
    - Esconde/vincula um item existente no local. Sem body.
    - Response `200 OK`: `{ "message": "Item escondido no local com sucesso" }` (`404 Not Found` se local ou item não existir)
- **DELETE `/locations/:id/items/:item_id`** (Admin 🔒)
    - Remove o vínculo do item escondido no local (sem deletar o item do banco). Sem body.
    - Response `200 OK`: `{ "message": "Item removido do local com sucesso" }` (`404 Not Found` se local ou item não existir)

### Items (Armas, Armaduras, Artefatos, Poções)
- **GET `/items`** (Público)
    - Query Params Opcionais: `?type=ItemType&search=texto&rarity=texto`
    - Response `200 OK`: `MinimalResource[]` (retorna `[]` quando vazio)
- **GET `/items/:id`** (Público)
    - Response `200 OK`: `ItemResponse`
- **POST `/items`** (Admin 🔒)
    - Request: `{ "name": "string", "type": "ItemType", "lore": "string", "image_url": "string", "properties": ItemProperties }`
    - Response `201 Created`: Item criado
- **PUT `/items/:id`** (Admin 🔒)
    - Request (Atualização Parcial ou Completa): `{ "name"?: "string", "type"?: "ItemType", "lore"?: "string", "image_url"?: "string", "properties"?: ItemProperties }`
    - Response `200 OK`: Item atualizado (`404 Not Found` se não existir)
- **DELETE `/items/:id`** (Admin 🔒)
    - Response `200 OK`: `{ "message": "Item removido com sucesso" }` (`404 Not Found` se não existir)

---

## 3. Data Transfer Objects (TypeScript Schemas)

```typescript
export type UserRole = 'PLAYER' | 'ADMIN';
export type LocationType = 'CITY' | 'DUNGEON' | 'HOUSE' | 'CASTLE' | 'HISTORIC';
export type EntityType = 'MONSTER' | 'NPC' | 'GOD' | 'DEMIGOD';
export type ItemType = 'WEAPON' | 'ARMOR' | 'ARTIFACT' | 'POTION';

export interface UserResponse {
  id: number;
  name: string;
  email: string;
  role: UserRole;
}

export interface AuthResponse {
  token: string;
  token_type: 'Bearer';
  expires_in: number;
  user: UserResponse;
}

export interface AbilityScores {
  STR: number;
  DEX: number;
  CON: number;
  INT: number;
  WIS: number;
  CHA: number;
}

export interface MulticlassEntry {
  class: string;
  subclass?: string;
  level: number;
  hit_die_type?: string;
}

export interface SavingThrow {
  proficient: boolean;
  misc_bonus?: number;
  advantage_note?: string;
}

export interface SavingThrows {
  STR: SavingThrow;
  DEX: SavingThrow;
  CON: SavingThrow;
  INT: SavingThrow;
  WIS: SavingThrow;
  CHA: SavingThrow;
}

export interface SkillEntry {
  proficient: boolean;
  half_proficient?: boolean;
  expertise: boolean;
  misc_bonus?: number;
}

export interface CharacterSkills {
  acrobatics: SkillEntry;
  animal_handling: SkillEntry;
  arcana: SkillEntry;
  athletics: SkillEntry;
  deception: SkillEntry;
  history: SkillEntry;
  insight: SkillEntry;
  intimidation: SkillEntry;
  investigation: SkillEntry;
  medicine: SkillEntry;
  nature: SkillEntry;
  perception: SkillEntry;
  performance: SkillEntry;
  persuasion: SkillEntry;
  religion: SkillEntry;
  sleight_of_hand: SkillEntry;
  stealth: SkillEntry;
  survival: SkillEntry;
}

export interface MovementSpeeds {
  walk?: string;
  fly?: string;
  swim?: string;
  climb?: string;
  burrow?: string;
  hover?: boolean;
}

export interface HitDicePool {
  die_type: string;
  total: number;
  used: number;
}

export interface DeathSaves {
  successes: number; // 0..3
  failures: number;  // 0..3
}

export interface ResourceTracker {
  name: string;
  current: number;
  max: number;
  reset_on?: 'SHORT_REST' | 'LONG_REST' | 'DAWN' | 'OTHER' | string;
  notes?: string;
}

export interface CharacterAttack {
  name: string;
  action_type?: 'ACTION' | 'BONUS_ACTION' | 'REACTION' | 'FREE' | string;
  ability?: 'STR' | 'DEX' | 'CON' | 'INT' | 'WIS' | 'CHA' | string;
  proficient?: boolean;
  attack_bonus?: string;
  range?: string;
  damage?: string;
  damage_type?: string;
  save_dc?: string;
  properties?: string;
  notes?: string;
}

export interface CharacterAction {
  name: string;
  action_type?: 'ACTION' | 'BONUS_ACTION' | 'REACTION' | 'SPECIAL' | string;
  description?: string;
  uses_max?: number;
  uses_current?: number;
  reset_on?: 'SHORT_REST' | 'LONG_REST' | 'DAWN' | 'PASSIVE' | string;
}

export interface SpellSlotLevel {
  total: number;
  used: number;
}

export interface SpellSlots {
  '1': SpellSlotLevel;
  '2': SpellSlotLevel;
  '3': SpellSlotLevel;
  '4': SpellSlotLevel;
  '5': SpellSlotLevel;
  '6': SpellSlotLevel;
  '7': SpellSlotLevel;
  '8': SpellSlotLevel;
  '9': SpellSlotLevel;
}

export interface PactMagicSlots {
  slot_level: number;
  total: number;
  used: number;
}

export interface SpellEntry {
  name: string;
  level: number; // 0..9
  school?: string;
  casting_time?: string;
  range?: string;
  components?: string;
  material_components?: string;
  duration?: string;
  ritual?: boolean;
  concentration?: boolean;
  prepared: boolean;
  always_prepared?: boolean;
  source?: string;
  description?: string;
  higher_levels?: string;
}

export interface Spellcasting {
  spellcasting_class?: string;
  spellcasting_ability?: string;
  spell_save_dc: number;
  spell_attack_bonus: number;
  max_prepared_spells?: number;
  spell_slots: SpellSlots;
  pact_magic?: PactMagicSlots | null;
  cantrips?: string[];
  spells?: SpellEntry[];
}

export interface Currency {
  cp: number;
  sp: number;
  ep: number;
  gp: number;
  pp: number;
}

export interface InventoryItem {
  name: string;
  category?: 'WEAPON' | 'ARMOR' | 'SHIELD' | 'POTION' | 'SCROLL' | 'WONDROUS' | 'GEAR' | 'AMMUNITION' | 'TOOL' | 'TREASURE' | string;
  rarity?: string;
  quantity: number;
  weight?: string;
  value?: string;
  container?: string;
  equipped: boolean;
  requires_attunement?: boolean;
  attuned: boolean;
  charges_max?: number;
  charges_current?: number;
  description?: string;
}

export interface FeatureEntry {
  name: string;
  source?: string;
  level_gained?: number;
  description?: string;
  uses_max?: number;
  uses_current?: number;
  reset_on?: 'SHORT_REST' | 'LONG_REST' | 'DAWN' | 'PASSIVE' | string;
}

export interface CharacterAppearance {
  age?: string;
  gender?: string;
  pronouns?: string;
  height?: string;
  weight?: string;
  eyes?: string;
  skin?: string;
  hair?: string;
  distinguishing_marks?: string;
}

export interface CompanionEntry {
  name: string;
  type?: string; // Ex: Familiar, Mount, Steel Defender, Animal Companion
  creature_type?: string;
  armor_class?: number;
  max_hp?: number;
  current_hp?: number;
  speed?: string;
  notes?: string;
}

export interface SessionNote {
  title: string;
  date?: string;
  content: string;
}

export interface CharacterSheetData {
  // 1. Identidade & Multiclasse
  player_name?: string;
  subrace?: string;
  background?: string;
  alignment?: string;
  size?: string;
  creature_type?: string;
  faith?: string;
  lifestyle?: string;
  xp?: number;
  inspiration?: boolean;
  multiclass?: MulticlassEntry[];

  // 2. Atributos Base
  attributes?: AbilityScores;

  // 3. Testes de Resistência
  saving_throws?: SavingThrows;
  saving_throw_notes?: string;

  // 4. Todas as 18 Perícias
  skills?: CharacterSkills;

  // 5. Combate, Defesas, Sentidos & Vitalidade
  armor_class?: number;
  armor_class_formula?: string;
  initiative_bonus?: number;
  speed?: string;
  speeds?: MovementSpeeds;
  proficiency_bonus?: number;
  max_hp?: number;
  current_hp?: number;
  temp_hp?: number;
  hit_dice_total?: number;
  hit_dice_used?: number;
  hit_die_type?: string;
  hit_dice_pools?: HitDicePool[];
  death_saves?: DeathSaves;
  exhaustion?: number; // 0..6
  passive_perception?: number;
  passive_investigation?: number;
  passive_insight?: number;
  senses?: string[];
  damage_resistances?: string[];
  damage_immunities?: string[];
  damage_vulnerabilities?: string[];
  condition_immunities?: string[];
  conditions?: string[];
  concentrating_on?: string;
  combat_resources?: ResourceTracker[];

  // 6. Ataques, Armas & Ações Especiais
  attacks?: CharacterAttack[];
  special_actions?: CharacterAction[];

  // 7. Magias (Spellcasting)
  spellcasting?: Spellcasting;

  // 8. Equipamento, Carga, Sintonização & Tesouro
  currency?: Currency;
  carrying_capacity_lb?: number;
  attunement_slots_max?: number;
  treasure?: string;
  inventory?: InventoryItem[];

  // 9. Características, Talentos & Proficiências
  background_feature?: FeatureEntry;
  racial_traits?: FeatureEntry[];
  class_features?: FeatureEntry[];
  feats?: FeatureEntry[];
  armor_proficiencies?: string[];
  weapon_proficiencies?: string[];
  tool_proficiencies?: string[];
  other_proficiencies?: string[];
  languages?: string[];

  // 10. Roleplay, Aparência, Companheiros & Diário
  personality_traits?: string;
  ideals?: string;
  bonds?: string;
  flaws?: string;
  appearance?: CharacterAppearance;
  backstory?: string;
  organization_name?: string;
  organization_symbol_url?: string;
  allies_and_organizations?: string;
  companions?: CompanionEntry[];
  quests?: string[];
  session_notes?: SessionNote[];
  notes?: string;
}

export interface CharacterSummaryResponse {
  id: number;
  user_id: number;
  name: string;
  class: string;
  subclass: string;
  race: string;
  level: number;
  avatar_url: string;
  is_public: boolean;
  created_at: string;
  updated_at: string;
}

export interface CharacterResponse extends CharacterSummaryResponse {
  sheet_data: CharacterSheetData | null;
}

export interface MinimalResource {
  id: number;
  name: string;
  type: string;
}

export interface Action {
  name: string;
  type?: string;
  hit?: string;
  reach?: string;
  damage?: string;
  effect?: string;
}

export interface LegendaryAction {
  name: string;
  effect: string;
}

export interface MonsterStats {
  armor_class?: number;
  hit_points?: string;
  speed?: string;
  attributes?: Record<string, number>; // Ex: { STR: 10, DEX: 14, CON: 12, INT: 16, WIS: 14, CHA: 18 }
  saving_throws?: string[];
  skills?: string[];
  damage_resistances?: string[];
  damage_immunities?: string[];
  condition_immunities?: string[];
  senses?: string[];
  languages?: string[];
  challenge_rating?: string;
  actions?: Action[];
  legendary_actions?: LegendaryAction[];
}

export interface SpecialEffect {
  name: string;
  description: string;
}

export interface ItemProperties {
  weapon_type?: string;
  subtype?: string;
  rarity?: string;
  attunement_required?: boolean;
  damage?: string;
  damage_type?: string;
  weight?: string; // IMPORTANTE: enviar como string (ex: "2.5 lb.")
  magic_bonus?: string;
  special_effects?: SpecialEffect[];
  curse?: string;
}

export interface EntityResponse {
  id: number;
  name: string;
  type: EntityType;
  lore: string;
  image_url: string;
  stats: MonsterStats | null;
  locations: MinimalResource[];
  drops: MinimalResource[];
}

export interface LocationResponse {
  id: number;
  name: string;
  type: LocationType;
  lore: string;
  image_url: string;
  sub_areas: MinimalResource[];
  entities: MinimalResource[];
  hidden_items: MinimalResource[];
  entity_drops: MinimalResource[];
}

export interface ItemResponse {
  id: number;
  name: string;
  type: ItemType;
  lore: string;
  image_url: string;
  properties: ItemProperties | null;
  locations: MinimalResource[];
  dropped_by: MinimalResource[];
}
```
