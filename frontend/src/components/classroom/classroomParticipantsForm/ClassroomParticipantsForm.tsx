import React, { useEffect, useState } from "react";
import "./ClassroomParticipantsForm.css";
import {
  AccessType,
  ClassroomParticipant,
  ClassroomParticipantCollection,
} from "../../../models/classroomParticipant";
import {
  deleteClassroomParticipant,
  getAllClassroomParticipants,
  updateClassroomParticipant,
} from "../../../services/classroomParticipants";
import { useAuthHook } from "../../../hooks/useAuthStore";
import { Classroom } from "../../../models/classroom";
import { RxCross2 } from "react-icons/rx";
import { createClassroomInvitation } from "../../../services/classroomInvitations";

export interface ClassroomParticipantsForm {
  classroom: Classroom;
}

const ClassroomParticipantsForm: React.FC<ClassroomParticipantsForm> = ({
  classroom,
}) => {
  const [username, setUsername] = useState("");
  const [invitationAccessType, setInvitationAccessType] = useState<AccessType>(
    AccessType.Editor,
  );
  const { user } = useAuthHook();
  const [participants, setParticipants] =
    useState<ClassroomParticipantCollection>();

  useEffect(() => {
    const fetchParticipants = async () => {
      try {
        const participantCollection = await getAllClassroomParticipants(
          classroom.uuid,
        );
        setParticipants(participantCollection);
      } catch (error) {
        console.error("Error fetching participants:", error);
      }
    };

    fetchParticipants();
  }, [classroom]);

  const handleInvite = async () => {
    if (username.trim()) {
      await createClassroomInvitation(
        classroom.uuid,
        username,
        invitationAccessType,
      );
    }
  };

  const handleSelectChange = async (
    participant: ClassroomParticipant,
    newAccessType: string,
  ) => {
    if (!participants) {
      return;
    }

    const updatedParticipant = await updateClassroomParticipant(
      classroom.uuid,
      participant.uuid,
      newAccessType,
    );

    const updatedParticipants = participants.participants.map((p) =>
      p.uuid === participant.uuid ? updatedParticipant : p,
    );

    setParticipants({
      ...participants,
      participants: updatedParticipants,
    });
  };

  const handleDeleteParticipant = async (participant: ClassroomParticipant) => {
    if (!participants) {
      return;
    }

    await deleteClassroomParticipant(classroom.uuid, participant.uuid);

    const updatedParticipants =
      participants?.participants?.filter((p) => p.uuid !== participant.uuid) ??
      [];

    setParticipants({
      ...participants,
      participants: updatedParticipants,
    });
  };

  const accessTypeOptions: string[] = Object.values(AccessType).filter(
    (accessType) => accessType !== "owner",
  );

  return (
    <div className="form-container">
      <h3 className="participants-title">Participants</h3>
      {classroom.userAccessType === AccessType.Owner && (
        <div className="invitation-panel">
          <input
            type="text"
            placeholder="@username"
            value={username}
            onChange={(e) => setUsername(e.target.value)}
            className="input-field"
          />
          <select
            value={AccessType.Editor}
            onChange={(event) =>
              setInvitationAccessType(event.target.value as AccessType)
            }
            className="role-select"
          >
            {accessTypeOptions.map((accessType) => (
              <option key={accessType} value={accessType}>
                {accessType}
              </option>
            ))}
          </select>
          <button onClick={handleInvite} className="invite-button">
            Invite
          </button>
        </div>
      )}

      <div className="participants-list">
        {participants?.participants.map((participant) => (
          <div key={participant.uuid} className="participant-item">
            <div>
              <strong>{participant.name}</strong>{" "}
              {participant.name === user?.name && <span>(You)</span>}
            </div>

            {classroom.userAccessType === AccessType.Owner ? (
              participant.accessType === AccessType.Owner ? (
                <p className="role">{participant.accessType}</p>
              ) : (
                <div className="participant-item__settings">
                  <select
                    value={participant.accessType}
                    onChange={(event) =>
                      handleSelectChange(participant, event.target.value)
                    }
                    className="role-select"
                  >
                    {accessTypeOptions.map((accessType) => (
                      <option key={accessType} value={accessType}>
                        {accessType}
                      </option>
                    ))}
                  </select>
                  <RxCross2
                    onClick={() => handleDeleteParticipant(participant)}
                  />
                </div>
              )
            ) : (
              <p className="role">{participant.accessType}</p>
            )}
          </div>
        ))}
      </div>
    </div>
  );
};

export default ClassroomParticipantsForm;
