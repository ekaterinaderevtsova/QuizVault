import axios, { AxiosInstance } from "axios";
import { getAccessToken, localAuth, telegramAuth } from "./auth";
import { ENV_TYPE_DEV } from "../store/authStore";

const envType = import.meta.env.VITE_ENV_TYPE || "___";
const MAX_RETRIES = 5;

export const axiosInstance: AxiosInstance = axios.create({
  baseURL: import.meta.env.VITE_API_URL,
  withCredentials: true,
});

axiosInstance.interceptors.request.use(
  (config) => {
    const token = getAccessToken();
    if (token) {
      config.headers.Authorization = `Bearer ${token}`;
    }
    return config;
  },
  (error) => Promise.reject(error),
);

axiosInstance.interceptors.response.use(
  (response) => response,
  async (error) => {
    const originalRequest = error.config;

    if (
      !error.response ||
      error.response.status !== 401 ||
      originalRequest._retryCount >= MAX_RETRIES
    ) {
      return Promise.reject(error);
    }

    originalRequest._retryCount = (originalRequest._retryCount || 0) + 1;

    try {
      console.log(
        `Refreshing token... Attempt: ${originalRequest._retryCount}`,
      );

      if (envType === ENV_TYPE_DEV) {
        await localAuth();
      } else {
        const initData = window.Telegram?.WebApp.initData;
        const telegramUser = window.Telegram?.WebApp.initDataUnsafe?.user;

        if (!initData || !telegramUser) {
          console.error("Telegram authentication data is missing.");
          return Promise.reject(error);
        }

        await telegramAuth(telegramUser.id, initData, telegramUser.username);
      }

      return axiosInstance(originalRequest);
    } catch (refreshError) {
      console.error("Token refresh failed", refreshError);
      return Promise.reject(refreshError);
    }
  },
);
