import React, { useEffect, useState } from "react";
import "./ExercisePage.css";
import Spinner from "../../components/spinner/Spinner";
import { useParams } from "react-router-dom";
import Header from "../../components/header/Header";
import { useModuleStoreHook } from "../../hooks/useModuleStore";
import { createExercises } from "../../services/exercise";
import { ExerciseCollection } from "../../models/exercise";

export interface Exercise {
  uuid: string;
  sentence: string;
  answer: string;
}

function ExerciseItem({
  exercise,
  userAnswer,
  onInputChange,
  isCorrect,
}: {
  exercise: Exercise;
  userAnswer: string;
  onInputChange: (uuid: string, value: string) => void;
  isCorrect: boolean | null;
}) {
  const handleChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    onInputChange(exercise.uuid, e.target.value);
  };

  return (
    <div className="exercise-item" key={exercise.uuid}>
      <p className="exercise-sentence">
        {exercise.sentence.split("__").map((part, index, arr) => (
          <React.Fragment key={index}>
            {part}
            {index < arr.length - 1 && (
              <input
                className={`exercise-input ${
                  isCorrect === null ? "" : isCorrect ? "correct" : "incorrect"
                }`}
                type="text"
                value={userAnswer || ""}
                onChange={handleChange}
                style={{ width: "105px" }}
              />
            )}
          </React.Fragment>
        ))}
      </p>
    </div>
  );
}

function ExercisePage() {
  const [isLoading, setIsLoading] = useState<boolean>(false);
  const { classroomUuid, moduleUuid } = useParams();

  const { moduleCollection, fetchModules } = useModuleStoreHook();
  const module = moduleCollection?.modules.find(
    (moduleItem) => moduleItem.uuid === moduleUuid,
  );

  const [exerciseCollection, setExerciseCollection] =
    useState<ExerciseCollection>();
  const [userAnswers, setUserAnswers] = useState<Record<string, string>>({});
  const [validationResults, setValidationResults] = useState<
    Record<string, boolean | null>
  >({});
  const [isValidated, setIsValidated] = useState(false);

  // const { exerciseCollection, loading, fetchExercises } =
  //   useExerciseStoreHook();

  // useEffect(() => {
  //   if (module && module.wordCount > 0) {
  //     fetchExercises(module.classroomUuid, module.uuid);
  //   }
  // }, [module, fetchExercises]);

  useEffect(() => {
    const fetchData = async () => {
      if (!moduleCollection && classroomUuid) {
        fetchModules(classroomUuid);
      }

      if (module && module.wordCount > 0) {
        setIsLoading(true);
        try {
          const exercises = await createExercises(
            module.classroomUuid,
            module.uuid,
          );
          setExerciseCollection(exercises);
        } catch (error) {
          console.error("Error fetching exercises:", error);
        } finally {
          setIsLoading(false);
        }
      }
    };

    fetchData();
  }, [classroomUuid, module, moduleCollection, fetchModules]);

  const handleStartGenerating = async () => {
    if (module && module.wordCount > 0) {
      setIsLoading(true);
      try {
        const exercises = await createExercises(
          module.classroomUuid,
          module.uuid,
        );
        setExerciseCollection(exercises);
      } catch (error) {
        console.error("Error fetching exercises:", error);
      } finally {
        setValidationResults({});
        setUserAnswers({});
        setIsValidated(false);
        setIsLoading(false);
      }
    }
  };

  const handleInputChange = (uuid: string, value: string) => {
    setUserAnswers((prev) => ({ ...prev, [uuid]: value }));
  };

  const validateAnswers = () => {
    if (!exerciseCollection) return;

    const results: Record<string, boolean> = {};
    exerciseCollection.exercises.forEach((exercise) => {
      if (!userAnswers[exercise.uuid]) {
        return (results[exercise.uuid] = false);
      }
      results[exercise.uuid] =
        userAnswers[exercise.uuid].toLowerCase() ===
        exercise.answer.toLowerCase();
    });

    setValidationResults(results);
    setIsValidated(true);
  };

  return (
    <div className="exercise-page">
      {module && (
        <Header
          title={module.name}
          backLink={`/classroom/${classroomUuid}/module/${moduleUuid}`}
        />
      )}

      <h1>Exercise</h1>
      <p> Fill in the gaps with the words given.</p>

      {exerciseCollection && (
        <div className="exercise-word-list">
          {exerciseCollection?.words.map((word, index) => (
            <span key={index}>
              {word}
              {index < exerciseCollection.words.length - 1 &&
                "\u00A0\u00A0\u00A0\u00A0"}
            </span>
          ))}
        </div>
      )}

      {isLoading ? (
        <Spinner text="Loading exercises..." />
      ) : (
        exerciseCollection && (
          <>
            <div className="exercise-list">
              {exerciseCollection.exercises.map((exercise) => (
                <ExerciseItem
                  exercise={exercise}
                  key={exercise.uuid}
                  userAnswer={userAnswers[exercise.uuid] || ""}
                  onInputChange={handleInputChange}
                  isCorrect={
                    isValidated ? validationResults[exercise.uuid] : null
                  }
                />
              ))}
            </div>
            <div className="exercise-check-button__wrapper">
              {exerciseCollection.exercises.length > 0 && (
                <button className="validate-button" onClick={validateAnswers}>
                  Check Answers
                </button>
              )}
            </div>

            <button
              className="generate-exercise-button"
              onClick={handleStartGenerating}
            >
              Generate a new exercise
            </button>
          </>
        )
      )}
    </div>
  );
}

export default ExercisePage;
