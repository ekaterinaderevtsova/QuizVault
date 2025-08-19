import { AxiosResponse } from "axios";
import {
  Classroom,
  ClassroomCollection,
  LevelType,
  UpdateClassroomPayload,
} from "../models/classroom";
import { axiosInstance } from "./axiosInstance";
import { getAccessToken } from "./auth";

export const getAllClassrooms = async () => {
  try {
    const response: AxiosResponse<ClassroomCollection> =
      await axiosInstance.get("/classroom/classrooms");

    console.log(response.data);

    return response.data;
  } catch (error) {
    console.error("Error fetching classrooms:", error);
    throw new Error("Failed to fetch classrooms");
  }
};

export const createClassroom = async (name: string, level: LevelType) => {
  try {
    const response: AxiosResponse<Classroom> = await axiosInstance.post(
      "/classroom/classrooms",
      {
        name: name,
        level: level,
      },
    );

    console.log(response.data);

    return response.data;
  } catch (error) {
    console.error("Error create classroom:", error);
    throw new Error("Failed to create classroom");
  }
};

export const updateСlassroom = async (
  updateСlassroomPayload: UpdateClassroomPayload,
) => {
  try {
    const accessToken = getAccessToken();
    if (!accessToken) {
      throw new Error("Access token is missing");
    }

    const { uuid, ...fields } = updateСlassroomPayload;
    const payload = Object.fromEntries(
      Object.entries(fields).filter(
        ([, value]) => value !== undefined && value !== null,
      ),
    );

    const response: AxiosResponse<Classroom> = await axiosInstance.patch(
      `/classroom/classrooms/${uuid}`,
      payload,
    );

    return response.data;
  } catch (error) {
    console.error("Error fetching user classrooms:", error);
    throw new Error("Failed to fetch classrooms");
  }
};

export const deleteClassroom = async (classroomUuid: string) => {
  try {
    const accessToken = getAccessToken();
    if (!accessToken) {
      throw new Error("Access token is missing");
    }

    const response: AxiosResponse<Classroom> = await axiosInstance.delete(
      `/classroom/classrooms/${classroomUuid}`,
    );

    console.log(response.data);
    return response.data;
  } catch (error) {
    console.error("Error delete classroom:", error);
    throw new Error("Failed to delete classroom");
  }
};

export const leaveClassroom = async (classroomUuid: string) => {
  try {
    const accessToken = getAccessToken();
    if (!accessToken) {
      throw new Error("Access token is missing");
    }

    const response: AxiosResponse<Classroom> = await axiosInstance.delete(
      `/classroom/classrooms/${classroomUuid}/exit`,
    );

    console.log(response.data);
    return response.data;
  } catch (error) {
    console.error("Error delete classroom:", error);
    throw new Error("Failed to delete classroom");
  }
};
