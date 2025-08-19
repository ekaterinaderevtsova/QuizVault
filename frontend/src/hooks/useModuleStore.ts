import { useModuleStore } from "../store/moduleStore";

export const useModuleStoreHook = () => {
  const moduleCollection = useModuleStore((state) => state.moduleCollection);
  const loading = useModuleStore((state) => state.loading);
  const error = useModuleStore((state) => state.error);
  const fetchModules = useModuleStore((state) => state.fetchModules);
  const setModuleCollection = useModuleStore(
    (state) => state.setModuleCollection,
  );

  return {
    moduleCollection,
    loading,
    error,
    fetchModules,
    setModuleCollection,
  };
};
