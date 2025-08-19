package dto

type WordType string

const (
	Noun        WordType = "noun"
	Verb        WordType = "verb"
	Adjective   WordType = "adjective"
	Adverb      WordType = "adverb"
	Conjunction WordType = "conjunction"
	Idiom       WordType = "idiom"
	Collocation WordType = "collocation"
	PhrasalVerb WordType = "phrasal verb"
	Expression  WordType = "expression"
)

type CreateWordPayload struct {
	//	ModuleUUID string     `json:"moduleUuid" validate:"required"`
	Word       string   `json:"word" validate:"required"`
	Example    string   `json:"example" validate:"required"`
	Definition string   `json:"definition" validate:"required"`
	Type       WordType `json:"type" validate:"oneof=noun verb adjective adverb conjunction idiom collocation phrasal verb expression"`
}

type GetAllWordsPayload struct {
	ModuleUUID string `json:"moduleUuid" validate:"required"`
}

type WordResponse struct {
	UUID       string   `json:"uuid" validate:"required"`
	ModuleUUID string   `json:"moduleUuid" validate:"required"`
	Word       string   `json:"word" validate:"required"`
	Example    string   `json:"example" validate:"required"`
	Definition string   `json:"definition" validate:"required"`
	Type       WordType `json:"type" validate:"oneof=noun verb adjective adverb conjunction idiom collocation phrasal verb expression"`
}

type UpdateWordPayload struct {
	Word       *string   `json:"word"`
	Example    *string   `json:"example"`
	Definition *string   `json:"definition"`
	Type       *WordType `json:"type" validate:"oneof=noun verb adjective adverb conjunction idiom collocation phrasal verb expression"`
}

type WordDestinationPayload struct {
	ClassroomUUID string `json:"classroomUuid" validate:"required"`
	ModuleUUID    string `json:"moduleUuid" validate:"required"`
}

type FoundWord struct {
	UUID          string   `json:"uuid" validate:"required"`
	Word          string   `json:"word" validate:"required"`
	ModuleUUID    string   `json:"moduleUuid" validate:"required"`
	ModuleName    string   `json:"moduleName" validate:"required"`
	ClassroomUUID string   `json:"classroomUuid" validate:"required"`
	ClassroomName string   `json:"classroomName" validate:"required"`
	Type          WordType `json:"type" validate:"required"`
}

type FoundWordsCollection struct {
	FoundWords []FoundWord `json:"foundWords" validate:"required"`
}

type GetAllWordsResponse struct {
	Words []WordResponse `json:"words" validate:"required"`
}

type GenerateWordDetailsPayload struct {
	Word string   `json:"word" validate:"required"`
	Type WordType `json:"type" validate:"oneof=noun verb adjective adverb conjunction idiom collocation phrasal verb expression"`
}

type GenerateDefinitionResponse struct {
	Definition string `json:"definition" validate:"required"`
}

type GenerateExampleResponse struct {
	Example string `json:"example" validate:"required"`
}
