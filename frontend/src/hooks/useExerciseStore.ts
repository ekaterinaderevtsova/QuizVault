import { useExerciseStore } from "../store/exerciseStore";

export const useExerciseStoreHook = () => {
  const exerciseCollection = useExerciseStore(
    (state) => state.exerciseCollection,
  );
  const loading = useExerciseStore((state) => state.loading);
  const error = useExerciseStore((state) => state.error);
  const fetchExercises = useExerciseStore((state) => state.fetchExercises);
  const setExerciseCollection = useExerciseStore(
    (state) => state.setExerciseCollection,
  );

  return {
    exerciseCollection,
    loading,
    error,
    fetchExercises,
    setExerciseCollection,
  };
};
