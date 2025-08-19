// export interface CreateExercisePayload {
//   moduleUuids: string;
//   number: string;
//   level: string;
// }

export interface Exercise {
  uuid: string;
  sentence: string;
  answer: string;
}

export interface ExerciseCollection {
  exercises: Exercise[];
  words: string[];
}
