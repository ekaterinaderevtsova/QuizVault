package dto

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
	ModuleUUID string `json:"moduleUuids" validate:"required"`
	//	Number     int    `json:"number" validate:"required"`
	//Level Level `json:"level" validate:"required"`
}

type Exercise struct {
	UUID     string `json:"uuid" validate:"required"`
	Sentence string `json:"sentence" validate:"required"`
	Answer   string `json:"answer" validate:"required"`
}

type ExerciseCollection struct {
	Exercises []Exercise `json:"exercises" validate:"required"`
	Words     []string   `json:"words" validate:"required"`
}
