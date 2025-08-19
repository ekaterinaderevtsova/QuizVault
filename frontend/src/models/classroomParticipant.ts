export enum AccessType {
  Owner = "owner",
  Editor = "editor",
  Viewer = "viewer",
}

export interface ClassroomParticipant {
  uuid: string;
  name: string;
  accessType: AccessType;
}

export interface ClassroomInvitee {
  uuid: string;
  name: string;
  accessType: AccessType;
  invitationUuid: string;
}

export interface ClassroomParticipantCollection {
  participants: ClassroomParticipant[];
  invitees: ClassroomInvitee[];
}
