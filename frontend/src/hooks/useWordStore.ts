import { useWordStore } from "../store/wordStore";

export const useWordStoreHook = () => {
  const moduleUuid = useWordStore((state) => state.moduleUuid);
  const wordCollection = useWordStore((state) => state.wordCollection);
  const loading = useWordStore((state) => state.loading);
  const error = useWordStore((state) => state.error);
  const fetchWords = useWordStore((state) => state.fetchWords);
  const setWordCollection = useWordStore((state) => state.setWordCollection);

  return {
    moduleUuid,
    wordCollection,
    loading,
    error,
    fetchWords,
    setWordCollection,
  };
};
