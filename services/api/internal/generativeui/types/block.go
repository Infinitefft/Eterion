package types

type Block struct {
	ID           string         `json:"id"`
	InitialState map[string]any `json:"initialState"`
}
