import { AxiosResponse } from "axios";
import { ExerciseCollection } from "../models/exercise";
import { getAccessToken } from "./auth";
import { axiosInstance } from "./axiosInstance";

export const createExercises = async (
  classroomUuid: string,
  moduleUuid: string,
) => {
  try {
    const accessToken = getAccessToken();
    if (!accessToken) {
      throw new Error("Access token is missing");
    }

    const response: AxiosResponse<ExerciseCollection> = await axiosInstance.get(
      `classroom/classrooms/${classroomUuid}/modules/${moduleUuid}/exercises`,
    );

    return response.data;
  } catch (error) {
    console.error("Error fetching user Exercises:", error);
    throw new Error("Failed to fetch Exercises");
  }
};
