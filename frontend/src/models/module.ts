export interface Module {
  uuid: string;
  classroomUuid: string;
  name: string;
  wordCount: number;
}

export interface ModuleCollection {
  modules: Module[];
}

export interface UpdateModulePayload {
  uuid: string;
  classroomUuid: string;
  name?: string;
}

export function getModuleNames(collection: ModuleCollection): string[] {
  return collection.modules.map((module) => module.name);
}

export function getModuleUuidByName(
  collection: ModuleCollection,
  name: string,
): string | undefined {
  const module = collection.modules.find((module) => module.name === name);
  return module?.uuid;
}
