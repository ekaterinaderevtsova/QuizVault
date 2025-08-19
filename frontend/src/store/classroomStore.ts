import { create } from "zustand";
import { ClassroomCollection } from "../models/classroom";
import { getAllClassrooms } from "../services/classroom";

interface ClassroomState {
  classroomCollection: ClassroomCollection | null;
  loading: boolean;
  error: string | null;
  fetchClassrooms: () => Promise<void>;
  setClassroomCollection: (collection: ClassroomCollection | null) => void;
}

export const useClassroomStore = create<ClassroomState>((set) => ({
  classroomCollection: null,
  loading: true,
  error: null,

  setClassroomCollection: (collection) =>
    set({ classroomCollection: collection }),

  fetchClassrooms: async () => {
    set({ loading: true, error: null });
    try {
      const classroomResponse = await getAllClassrooms();
      set({ classroomCollection: classroomResponse });
    } catch (err) {
      console.error("Failed to get Classrooms:", err);
      set({ error: "Failed to fetch Classrooms" });
    } finally {
      set({ loading: false });
    }
  },
}));
