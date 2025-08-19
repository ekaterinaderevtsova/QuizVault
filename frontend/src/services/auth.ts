import { axiosInstance } from "./axiosInstance";

/**
 * Авторизация через Telegram
 */
export const telegramAuth = async (
  telegramId: number,
  initData: string,
  name: string,
) => {
  try {
    const response = await axiosInstance.post("/user/telegram", {
      telegramId,
      initData,
      name,
    });

    saveAccessToken(response.data.accessToken);

    return response.data;
  } catch (error) {
    console.error("Error during Telegram auth:", error);
    throw new Error("Authentication failed");
  }
};

/**
 * Авторизация для локальной разработки
 */
export const localAuth = async () => {
  try {
    const response = await axiosInstance.get("/user/local-auth");

    saveAccessToken(response.data.accessToken);

    return response.data;
  } catch (error) {
    console.error("Error during Telegram auth:", error);
    throw new Error("Authentication failed");
  }
};

/**
 * Получение токенов из localStorage
 */
export const getAccessToken = () => {
  return localStorage.getItem("accessToken");
};

/**
 * Сохранение токена в localStorage
 */
export const saveAccessToken = (accessToken: string) => {
  localStorage.setItem("accessToken", accessToken);
};

/**
 * Удаление токена из localStorage
 */
export const clearAccessToken = () => {
  localStorage.removeItem("accessToken");
};
