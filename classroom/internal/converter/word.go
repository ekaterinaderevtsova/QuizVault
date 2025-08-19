package converter

import (
	"classroom/internal/domain"
	"classroom/internal/transport/http/dto"

	"github.com/google/uuid"
)

func GetTypeFromDomain(domainType domain.WordType) dto.WordType {
	switch domainType {
	case domain.Noun:
		return dto.Noun
	case domain.Verb:
		return dto.Verb
	case domain.Adjective:
		return dto.Adjective
	case domain.Adverb:
		return dto.Adverb
	case domain.Conjunction:
		return dto.Conjunction
	case domain.Idiom:
		return dto.Idiom
	case domain.Collocation:
		return dto.Collocation
	case domain.PhrasalVerb:
		return dto.PhrasalVerb
	case domain.Expression:
		return dto.Expression
	default:

		return dto.Noun
	}
}

func GetTypeFromDto(dtoType dto.WordType) domain.WordType {
	switch dtoType {
	case dto.Noun:
		return domain.Noun
	case dto.Verb:
		return domain.Verb
	case dto.Adjective:
		return domain.Adjective
	case dto.Adverb:
		return domain.Adverb
	case dto.Conjunction:
		return domain.Conjunction
	case dto.Idiom:
		return domain.Idiom
	case dto.Collocation:
		return domain.Collocation
	case dto.PhrasalVerb:
		return domain.PhrasalVerb
	case dto.Expression:
		return domain.Expression
	default:
		return domain.Noun
	}
}

func ToGetAllWordsPayload(userUUID uuid.UUID, moduleUUID uuid.UUID, classroomUUID uuid.UUID) *domain.GetAllWordsPayload {
	return &domain.GetAllWordsPayload{
		UserUUID:      userUUID,
		ModuleUUID:    moduleUUID,
		ClassroomUUID: classroomUUID,
	}
}

func ToGetAllWordsReponseFromService(words []domain.Word) *dto.GetAllWordsResponse {
	wordCollection := make([]dto.WordResponse, 0, len(words))
	for _, domainWord := range words {
		wordCollection = append(wordCollection, dto.WordResponse{
			UUID:       domainWord.UUID.String(),
			ModuleUUID: domainWord.ModuleUUID.String(),
			Word:       domainWord.Word,
			Example:    domainWord.Example,
			Definition: domainWord.Definition,
			Type:       GetTypeFromDomain(domainWord.Type),
		})
	}
	return &dto.GetAllWordsResponse{
		Words: wordCollection,
	}
}

func ToWordResponseFromService(word domain.Word) *dto.WordResponse {
	wordResponse := dto.WordResponse{
		UUID:       word.UUID.String(),
		ModuleUUID: word.ModuleUUID.String(),
		Word:       word.Word,
		Example:    word.Example,
		Definition: word.Definition,
		Type:       GetTypeFromDomain(word.Type),
	}
	return &wordResponse
}

func ToUpdateWordPayloadFromHandler(wordUUID, userUUID, classroomUUID uuid.UUID, word *dto.UpdateWordPayload) *domain.UpdateWordPayload {
	return &domain.UpdateWordPayload{
		UUID:          wordUUID,
		UserUUID:      userUUID,
		ClassroomUUID: classroomUUID,
		Word:          word.Word,
		Example:       word.Example,
		Definition:    word.Definition,
		Type:          (*domain.WordType)(word.Type),
	}
}

func ToCreateWordPayloadFromHandler(userUUID, moduleUUID, classroomUUID uuid.UUID, word *dto.CreateWordPayload) *domain.CreateWordPayload {
	return &domain.CreateWordPayload{
		UserUUID:      userUUID,
		ModuleUUID:    moduleUUID,
		ClassroomUUID: classroomUUID,
		Word:          word.Word,
		Example:       word.Example,
		Definition:    word.Definition,
		Type:          GetTypeFromDto(word.Type),
	}
}

func ToDeleteWordPayload(wordUUID, userUUID, classroomUUID uuid.UUID) *domain.DeleteWordPayload {
	return &domain.DeleteWordPayload{
		WordUUID:      wordUUID,
		UserUUID:      userUUID,
		ClassroomUUID: classroomUUID,
	}
}

func ToCopyWordPayload(wordUUID, userUUID, moduleUUID, classroomUUID uuid.UUID) *domain.CopyWordPayload {
	return &domain.CopyWordPayload{
		WordUUID:      wordUUID,
		UserUUID:      userUUID,
		ModuleUUID:    moduleUUID,
		ClassroomUUID: classroomUUID,
	}
}

func ToFindWordPayload(userUUID uuid.UUID, word string) *domain.FindWordPayload {
	return &domain.FindWordPayload{
		UserUUID: userUUID,
		Word:     word,
	}
}

func ToFoundWordsCollectionFromService(foundWords []domain.FoundWord) *dto.FoundWordsCollection {
	wordCollection := make([]dto.FoundWord, 0, len(foundWords))
	for _, domainFoundWord := range foundWords {
		wordCollection = append(wordCollection, dto.FoundWord{
			UUID:          domainFoundWord.UUID.String(),
			Word:          domainFoundWord.Word,
			ModuleUUID:    domainFoundWord.ModuleUUID.String(),
			ModuleName:    domainFoundWord.ModuleName,
			ClassroomUUID: domainFoundWord.ClassroomUUID.String(),
			ClassroomName: domainFoundWord.ClassroomName,
			Type:          GetTypeFromDomain(domainFoundWord.Type),
		})
	}
	return &dto.FoundWordsCollection{
		FoundWords: wordCollection,
	}
}

func ToGenerateWordDetailsPayload(wordDetails *dto.GenerateWordDetailsPayload, classroomUUID uuid.UUID) *domain.GenerateWordDetailsPayload {
	return &domain.GenerateWordDetailsPayload{
		Word:          wordDetails.Word,
		Type:          domain.WordType(wordDetails.Type),
		ClassroomUUID: classroomUUID,
	}
}

func ToGenerateDefinitionResponseFromService(details *domain.GenerateDefinition) *dto.GenerateDefinitionResponse {
	return &dto.GenerateDefinitionResponse{
		Definition: details.Definition,
	}
}

func ToGenerateExampleResponseFromService(details *domain.GenerateExample) *dto.GenerateExampleResponse {
	return &dto.GenerateExampleResponse{
		Example: details.Example,
	}
}
