import { AxiosResponse } from "axios";
import { axiosInstance } from "./axiosInstance";
import {
  ClassroomParticipant,
  ClassroomParticipantCollection,
} from "../models/classroomParticipant";
import { getAccessToken } from "./auth";

export const getAllClassroomParticipants = async (classroomUuid: string) => {
  try {
    const accessToken = getAccessToken();
    if (!accessToken) {
      throw new Error("Access token is missing");
    }

    const response: AxiosResponse<ClassroomParticipantCollection> =
      await axiosInstance.get(
        `/classroom/classrooms/${classroomUuid}/participants`,
      );

    console.log(response.data);

    return response.data;
  } catch (error) {
    console.error("Error fetching classrooms:", error);
    throw new Error("Failed to fetch classrooms");
  }
};

// export const createClassroom = async (name: string, level: LevelType) => {
//   try {
//     const response: AxiosResponse<Classroom> = await axiosInstance.post(
//       "/classroom/classrooms",
//       {
//         name: name,
//         level: level,
//       },
//     );

//     console.log(response.data);

//     return response.data;
//   } catch (error) {
//     console.error("Error create classroom:", error);
//     throw new Error("Failed to create classroom");
//   }
// };

export const updateClassroomParticipant = async (
  classroomUuid: string,
  participantUuid: string,
  newAccessType: string,
) => {
  try {
    const accessToken = getAccessToken();
    if (!accessToken) {
      throw new Error("Access token is missing");
    }

    const response: AxiosResponse<ClassroomParticipant> =
      await axiosInstance.patch(
        `/classroom/classrooms/${classroomUuid}/participants/${participantUuid}`,
        {
          accessType: newAccessType,
        },
      );

    return response.data;
  } catch (error) {
    console.error("Error update classroom's participant:", error);
    throw new Error("Failed to update classroom's participant");
  }
};

export const deleteClassroomParticipant = async (
  classroomUuid: string,
  participantUuid: string,
) => {
  try {
    const accessToken = getAccessToken();
    if (!accessToken) {
      throw new Error("Access token is missing");
    }

    const response: AxiosResponse<ClassroomParticipant> =
      await axiosInstance.delete(
        `/classroom/classrooms/${classroomUuid}/participants/${participantUuid}`,
      );

    console.log(response.data);
    return response.data;
  } catch (error) {
    console.error("Error delete classroom:", error);
    throw new Error("Failed to delete classroom");
  }
};
