export interface UpdateWordPayload {
  uuid: string;
  word?: string;
  type?: WordType;
  example?: string;
  definition?: string;
}

export enum WordType {
  Noun = "noun",
  Verb = "verb",
  Adjective = "adjective",
  Adverb = "adverb",
  Conjunction = "conjunction",
  Idiom = "idiom",
  Collocation = "collocation",
  PhrasalVerb = "phrasal verb",
  Expression = "expression",
}

export interface Word {
  uuid: string;
  word: string;
  example: string;
  definition: string;
  type: WordType;
  moduleUuid: string;
}

export interface FoundWord {
  uuid: string;
  word: string;
  moduleUuid: string;
  moduleName: string;
  classroomUuid: string;
  classroomName: string;
  type: WordType;
}

export interface WordCollection {
  words: Word[];
}

export interface GenerateDefinitionResponse {
  definition: string;
}

export interface GenerateExampleResponse {
  example: string;
}

export interface FoundWordCollection {
  foundWords: FoundWord[];
}
