import { create } from "zustand";
import { getAllModules } from "../services/module";
import { ModuleCollection } from "../models/module";

interface ModuleState {
  moduleCollection: ModuleCollection | null;
  loading: boolean;
  error: string | null;
  fetchModules: (classroomUuid: string) => Promise<void>;
  setModuleCollection: (collection: ModuleCollection | null) => void;
}

export const useModuleStore = create<ModuleState>((set) => ({
  moduleCollection: null,
  loading: true,
  error: null,

  // Функция для установки коллекции модулей вручную
  setModuleCollection: (collection) => set({ moduleCollection: collection }),

  // Функция для загрузки модулей с API
  fetchModules: async (classroomUuid: string) => {
    set({ loading: true, error: null });
    try {
      const moduleResponse = await getAllModules(classroomUuid);
      set({ moduleCollection: moduleResponse });
    } catch (err) {
      console.error("Failed to get modules:", err);
      set({ error: "Failed to fetch modules" });
    } finally {
      set({ loading: false });
    }
  },
}));
