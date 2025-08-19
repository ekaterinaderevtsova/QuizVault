package domain

import (
	"github.com/google/uuid"
)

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

type FindWordPayload struct {
	UserUUID uuid.UUID
	Word     string
}

type GetAllWordsPayload struct {
	UserUUID      uuid.UUID
	ModuleUUID    uuid.UUID
	ClassroomUUID uuid.UUID
}

type CreateWordPayload struct {
	UserUUID      uuid.UUID
	ModuleUUID    uuid.UUID
	ClassroomUUID uuid.UUID
	Word          string
	Example       string
	Definition    string
	Type          WordType
}

type UpdateWordPayload struct {
	UUID          uuid.UUID
	UserUUID      uuid.UUID
	ClassroomUUID uuid.UUID
	Word          *string
	Example       *string
	Definition    *string
	Type          *WordType
}

type DeleteWordPayload struct {
	WordUUID      uuid.UUID
	UserUUID      uuid.UUID
	ClassroomUUID uuid.UUID
}

type CopyWordPayload struct {
	UserUUID      uuid.UUID
	ClassroomUUID uuid.UUID
	ModuleUUID    uuid.UUID
	WordUUID      uuid.UUID
}

type GetWordPayload struct {
	ModuleUUID uuid.UUID
}

type Word struct {
	UUID       uuid.UUID
	ModuleUUID uuid.UUID
	Word       string
	Example    string
	Definition string
	Type       WordType
}

type FoundWord struct {
	UUID          uuid.UUID
	Word          string
	ModuleUUID    uuid.UUID
	ModuleName    string
	ClassroomUUID uuid.UUID
	ClassroomName string
	Type          WordType
}

type GenerateWordDetailsPayload struct {
	ClassroomUUID uuid.UUID
	Word          string
	Type          WordType
}

type WordExercise struct {
	Word string
}

type GenerateDefinition struct {
	Word       string
	Definition string
}

type GenerateExample struct {
	Example string
}
