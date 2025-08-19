import { useAuthStore } from "../store/authStore";

export const useAuthHook = () => {
  const user = useAuthStore((state) => state.user);
  const isAuthenticated = useAuthStore((state) => state.isAuthenticated);
  const loading = useAuthStore((state) => state.loading);
  const error = useAuthStore((state) => state.error);
  const initialize = useAuthStore((state) => state.initialize);

  return { user, isAuthenticated, loading, error, initialize };
};
