import { create } from "zustand";
import { ExerciseCollection } from "../models/exercise";
import { createExercises } from "../services/exercise";

interface ExerciseState {
  exerciseCollection: ExerciseCollection | null;
  loading: boolean;
  error: string | null;
  fetchExercises: (classroomUuid: string, moduleUuid: string) => Promise<void>;
  setExerciseCollection: (
    updater:
      | ExerciseCollection
      | ((prev: ExerciseCollection | null) => ExerciseCollection),
  ) => void;
}

export const useExerciseStore = create<ExerciseState>((set) => ({
  exerciseCollection: null,
  loading: false,
  error: null,

  fetchExercises: async (clasroomUuid, moduleUuid) => {
    set({ loading: true, error: null });
    try {
      const exerciseResponse = await createExercises(clasroomUuid, moduleUuid);
      set({ exerciseCollection: exerciseResponse });
    } catch (err) {
      console.error("Failed to fetch Exercises:", err);
      set({ error: "Failed to fetch Exercises" });
    } finally {
      set({ loading: false });
    }
  },

  setExerciseCollection: (updater) =>
    set((state) => ({
      exerciseCollection:
        typeof updater === "function"
          ? (
              updater as (prev: ExerciseCollection | null) => ExerciseCollection
            )(state.exerciseCollection)
          : updater,
    })),
}));
