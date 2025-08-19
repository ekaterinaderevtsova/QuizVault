package domain

import "github.com/google/uuid"

type Level string

const (
	A1 Level = "a1"
	A2 Level = "a2"
	B1 Level = "b1"
	B2 Level = "b2"
	C1 Level = "c1"
	C2 Level = "c2"
)

type CreateExercisePayload struct {
	UserUUID      uuid.UUID
	ModuleUUID    uuid.UUID
	ClassroomUUID uuid.UUID
}

type CreateExerciseParams struct {
	ExerciseInfo *CreateExercisePayload
	Words        *WordsForExercise
	Level        Level
}

type WordForExercise struct {
	Word string
	Type WordType
}

type WordsForExercise struct {
	Words      []WordForExercise
	WordsCount int
}

type Exercise struct {
	UUID     uuid.UUID
	Sentence string
	Answer   string
}

type ExerciseCollection struct {
	Exercises []Exercise
	Words     []string
}

type ExerciseWithWordsCollection struct {
	Exercises ExerciseCollection
	Words     []string
}

type Structure struct {
	Sentence string `json:"sentence"`
	Answer   string `json:"answer"`
}

type Prompt struct {
	Instructions   string            `json:"instructions"`
	TargetWords    []WordForExercise `json:"target_words"`
	SentenceNumber int               `json:"number_of_sentences"`
	Level          string            `json:"level"`
	Structure      Structure         `json:"structure"`
}

type ExercisePayload struct {
	Sentence string
	Answer   string
}

type ExercisePayloadCollection struct {
	Exercises []ExercisePayload
}
