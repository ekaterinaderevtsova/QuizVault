import { useClassroomStore } from "../store/classroomStore";

export const useClassroomStoreHook = () => {
  const classroomCollection = useClassroomStore(
    (state) => state.classroomCollection,
  );
  const loading = useClassroomStore((state) => state.loading);
  const error = useClassroomStore((state) => state.error);
  const fetchClassrooms = useClassroomStore((state) => state.fetchClassrooms);
  const setClassroomCollection = useClassroomStore(
    (state) => state.setClassroomCollection,
  );

  return {
    classroomCollection,
    loading,
    error,
    fetchClassrooms,
    setClassroomCollection,
  };
};
