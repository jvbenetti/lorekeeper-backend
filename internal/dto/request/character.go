package request

import "encoding/json"

type CreateCharacterRequest struct {
	Name      string          `json:"name"`
	Class     string          `json:"class"`
	Subclass  string          `json:"subclass"`
	Race      string          `json:"race"`
	Level     *int            `json:"level"`
	AvatarURL string          `json:"avatar_url"`
	IsPublic  bool            `json:"is_public"`
	SheetData json.RawMessage `json:"sheet_data"`
}

type UpdateCharacterRequest struct {
	Name      *string         `json:"name"`
	Class     *string         `json:"class"`
	Subclass  *string         `json:"subclass"`
	Race      *string         `json:"race"`
	Level     *int            `json:"level"`
	AvatarURL *string         `json:"avatar_url"`
	IsPublic  *bool           `json:"is_public"`
	SheetData json.RawMessage `json:"sheet_data"`
}
