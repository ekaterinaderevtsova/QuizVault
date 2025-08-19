import { AxiosResponse } from "axios";
import { axiosInstance } from "./axiosInstance";
import {
  Module,
  ModuleCollection,
  UpdateModulePayload,
} from "../models/module";

export const getAllModules = async (classroomUuid: string) => {
  try {
    const response: AxiosResponse<ModuleCollection> = await axiosInstance.get(
      `/classroom/classrooms/${classroomUuid}/modules`,
    );

    console.log(response.data);

    return response.data;
  } catch (error) {
    console.error("Error fetching user modules:", error);
    throw new Error("Failed to fetch modules");
  }
};

export const createModule = async (classroomUuid: string, name: string) => {
  try {
    const response: AxiosResponse<Module> = await axiosInstance.post(
      `/classroom/classrooms/${classroomUuid}/modules`,
      {
        name: name,
      },
    );

    console.log(response.data);

    return response.data;
  } catch (error) {
    console.error("Error fetching user modules:", error);
    throw new Error("Failed to create module");
  }
};

export const updateModule = async (module: UpdateModulePayload) => {
  try {
    const response: AxiosResponse<Module> = await axiosInstance.patch(
      `/classroom/classrooms/${module.classroomUuid}/modules/${module.uuid}`,
      {
        name: module.name,
      },
    );

    console.log(response.data);

    return response.data;
  } catch (error) {
    console.error("Error fetching user modules:", error);
    throw new Error("Failed to create module");
  }
};

export const deleteModule = async (module: Module) => {
  try {
    const response: AxiosResponse<Module> = await axiosInstance.delete(
      `/classroom/classrooms/${module.classroomUuid}/modules/${module.uuid}`,
    );

    console.log(response.data);

    return response.data;
  } catch (error) {
    console.error("Error fetching user modules:", error);
    throw new Error("Failed to delete module");
  }
};
