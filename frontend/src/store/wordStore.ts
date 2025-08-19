import { create } from "zustand";
import { getWords } from "../services/word";
import { WordCollection } from "../models/word";

interface WordState {
  moduleUuid: string | null;
  wordCollection: WordCollection | null;
  loading: boolean;
  error: string | null;
  fetchWords: (classroomUuid: string, moduleUuid: string) => Promise<void>;
  setWordCollection: (
    updater: WordCollection | ((prev: WordCollection | null) => WordCollection),
  ) => void;
}

export const useWordStore = create<WordState>((set) => ({
  moduleUuid: null,
  wordCollection: null,
  loading: false,
  error: null,

  fetchWords: async (classroomUuid, moduleUuid) => {
    set({ loading: true, error: null, moduleUuid });
    try {
      const wordResponse = await getWords(classroomUuid, moduleUuid);
      set({ wordCollection: wordResponse });
    } catch (err) {
      console.error("Failed to fetch words:", err);
      set({ error: "Failed to fetch words" });
    } finally {
      set({ loading: false });
    }
  },

  setWordCollection: (updater) =>
    set((state) => ({
      wordCollection:
        typeof updater === "function"
          ? (updater as (prev: WordCollection | null) => WordCollection)(
              state.wordCollection,
            )
          : updater,
    })),
}));
