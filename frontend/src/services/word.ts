import { AxiosResponse } from "axios";
import { axiosInstance } from "./axiosInstance";
import {
  FoundWordCollection,
  GenerateDefinitionResponse,
  GenerateExampleResponse,
  UpdateWordPayload,
  Word,
  WordCollection,
  WordType,
} from "../models/word";
import { getAccessToken } from "./auth";

export const getWords = async (classroomUuid: string, moduleUuid: string) => {
  try {
    const accessToken = getAccessToken();
    if (!accessToken) {
      throw new Error("Access token is missing");
    }

    const response: AxiosResponse<WordCollection> = await axiosInstance.get(
      `classroom/classrooms/${classroomUuid}/modules/${moduleUuid}/words`,
    );

    console.log(response.data);

    return response.data;
  } catch (error) {
    console.error("Error fetching user words:", error);
    throw new Error("Failed to fetch words");
  }
};

export const createWord = async (
  classroomUuid: string,
  newWordData: Omit<Word, "uuid">,
) => {
  try {
    const accessToken = getAccessToken();
    if (!accessToken) {
      throw new Error("Access token is missing");
    }

    const response: AxiosResponse<Word> = await axiosInstance.post(
      `classroom/classrooms/${classroomUuid}/modules/${newWordData.moduleUuid}/words`,
      {
        word: newWordData.word,
        example: newWordData.example,
        definition: newWordData.definition,
        type: newWordData.type,
      },
    );

    return response.data;
  } catch (error) {
    console.error("Error fetching user words:", error);
    throw new Error("Failed to fetch words");
  }
};

export const deleteWord = async (classroomUuid: string, wordUuid: string) => {
  try {
    const accessToken = getAccessToken();
    if (!accessToken) {
      throw new Error("Access token is missing");
    }

    const response: AxiosResponse<Word> = await axiosInstance.delete(
      `classroom/classrooms/${classroomUuid}/words/${wordUuid}`,
    );

    console.log(response.data);
    return response.data;
  } catch (error) {
    console.error("Error fetching user words:", error);
    throw new Error("Failed to fetch words");
  }
};

export const updateWord = async (
  classroomUuid: string,
  updateWordPayload: UpdateWordPayload,
) => {
  try {
    const accessToken = getAccessToken();
    if (!accessToken) {
      throw new Error("Access token is missing");
    }

    const { uuid, ...fields } = updateWordPayload;
    const payload = Object.fromEntries(
      Object.entries(fields).filter(
        ([, value]) => value !== undefined && value !== null,
      ),
    );

    const response: AxiosResponse<Word> = await axiosInstance.patch(
      `classroom/classrooms/${classroomUuid}/words/${uuid}`,
      payload,
    );

    return response.data;
  } catch (error) {
    console.error("Error editing user word:", error);
    throw new Error("Failed to edit word");
  }
};

export const copyWord = async (
  classroomUuid: string,
  moduleUuid: string,
  wordUuid: string,
) => {
  try {
    const accessToken = getAccessToken();
    if (!accessToken) {
      throw new Error("Access token is missing");
    }

    const response: AxiosResponse<Word> = await axiosInstance.post(
      `classroom/words/${wordUuid}`,
      { classroomUuid, moduleUuid },
    );

    return response.data;
  } catch (error) {
    console.error("Error copying user word:", error);
    throw new Error("Failed to copy word");
  }
};

export const generateExample = async (
  classroomUuid: string,
  word: string,
  type: WordType,
) => {
  try {
    const accessToken = getAccessToken();
    if (!accessToken) {
      throw new Error("Access token is missing");
    }

    const response: AxiosResponse<GenerateExampleResponse> =
      await axiosInstance.post(
        `classroom/classrooms/${classroomUuid}/words/generating/example`,
        {
          word: word,
          type: type,
        },
      );

    return response.data;
  } catch (error) {
    console.error("Error fetching user words:", error);
    throw new Error("Failed to fetch words");
  }
};

export const generateDefinition = async (
  classroomUuid: string,
  word: string,
  type: WordType,
) => {
  try {
    const accessToken = getAccessToken();
    if (!accessToken) {
      throw new Error("Access token is missing");
    }
    const response: AxiosResponse<GenerateDefinitionResponse> =
      await axiosInstance.post(
        `classroom/classrooms/${classroomUuid}/words/generating/definition`,
        {
          word: word,
          type: type,
        },
      );

    return response.data;
  } catch (error) {
    console.error("Error fetching user words:", error);
    throw new Error("Failed to fetch words");
  }
};

export const findWord = async (word: string) => {
  try {
    const accessToken = getAccessToken();
    if (!accessToken) {
      throw new Error("Access token is missing");
    }
    const response: AxiosResponse<FoundWordCollection> =
      await axiosInstance.get(`classroom/words/search?word=${word}`);

    return response.data;
  } catch (error) {
    console.error("Error finding words:", error);
    throw new Error("Failed to find words");
  }
};
