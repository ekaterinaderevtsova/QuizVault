import { AxiosResponse } from "axios";
import { axiosInstance } from "./axiosInstance";
import { AccessType, ClassroomInvitee } from "../models/classroomParticipant";
import { getAccessToken } from "./auth";

export const createClassroomInvitation = async (
  classroomUuid: string,
  username: string,
  accessType: AccessType,
) => {
  try {
    const response: AxiosResponse<ClassroomInvitee> = await axiosInstance.post(
      `/classroom/classrooms/${classroomUuid}/invitations`,
      {
        receiverName: username,
        accessType: accessType,
      },
    );

    console.log(response.data);

    return response.data;
  } catch (error) {
    console.error("Error create invitation:", error);
    throw error;
  }
};

export const deleteClassroomInvitation = async (
  classroomUuid: string,
  invitationUuid: string,
) => {
  try {
    const accessToken = getAccessToken();
    if (!accessToken) {
      throw new Error("Access token is missing");
    }

    const response: AxiosResponse = await axiosInstance.delete(
      `/classroom/classrooms/${classroomUuid}/invitations/${invitationUuid}`,
    );

    console.log(response.data);
    return response.data;
  } catch (error) {
    console.error("Error delete invitation:", error);
    throw new Error("Failed to delete invitation");
  }
};
