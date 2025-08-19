import { create } from "zustand";
import { localAuth, telegramAuth } from "../services/auth";
import { User } from "../models/auth";

const envType = import.meta.env.VITE_ENV_TYPE || "___";
export const ENV_TYPE_DEV = "dev";

interface AuthState {
  user: User | null;
  isAuthenticated: boolean;
  loading: boolean;
  error: string | null;
  initialize: () => Promise<void>;
}

export const useAuthStore = create<AuthState>((set) => ({
  user: null,
  isAuthenticated: false,
  loading: true,
  error: null,
  initialize: async () => {
    set({ loading: true, error: null });

    if (envType === ENV_TYPE_DEV) {
      // const accessToken = getAccessToken();

      // if (accessToken) {
      //   set({
      //     user: { telegramId: 701010101, initData: "initData", name: "John" },
      //     isAuthenticated: true,
      //     loading: false,
      //   });
      //   return;
      // }

      try {
        await localAuth();
        set({
          user: { telegramId: 701010101, initData: "initData", name: "John" },
          isAuthenticated: true,
        });
      } catch (err) {
        console.error("Authentication error:", err);
        set({ error: "Authentication failed", isAuthenticated: false });
      } finally {
        set({ loading: false });
      }
      return;
    }

    const initData = window.Telegram?.WebApp.initData;
    const telegramUser = window.Telegram?.WebApp.initDataUnsafe.user;

    // const accessToken = getAccessToken();

    // if (accessToken) {
    //   set({
    //     user: {
    //       telegramId: telegramUser?.id || 0,
    //       initData: initData || "",
    //       name: telegramUser?.username || "",
    //     },
    //     isAuthenticated: true,
    //     loading: false,
    //   });
    //   return;
    // }

    if (!initData || !telegramUser) {
      set({ error: "Failed to retrieve Telegram data", loading: false });
      return;
    }

    try {
      await telegramAuth(telegramUser.id, initData, telegramUser.username);
      set({
        user: {
          telegramId: telegramUser.id,
          initData: initData,
          name: telegramUser.username,
        },
        isAuthenticated: true,
      });
    } catch (err) {
      console.error("Authentication error:", err);
      set({ error: "Authentication failed", isAuthenticated: false });
    } finally {
      set({ loading: false });
    }
  },
}));
