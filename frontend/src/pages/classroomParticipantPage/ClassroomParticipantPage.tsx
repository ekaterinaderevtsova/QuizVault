import { useEffect, useState } from "react";
import {
  deleteClassroomParticipant,
  getAllClassroomParticipants,
  updateClassroomParticipant,
} from "../../services/classroomParticipants";
import "./ClassroomParticipantPage.css";
import { useAuthHook } from "../../hooks/useAuthStore";
import {
  AccessType,
  ClassroomInvitee,
  ClassroomParticipant,
  ClassroomParticipantCollection,
} from "../../models/classroomParticipant";
import {
  createClassroomInvitation,
  deleteClassroomInvitation,
} from "../../services/classroomInvitations";
import { RxCross2 } from "react-icons/rx";
import { useParams } from "react-router-dom";
import Header from "../../components/header/Header";
import { AxiosError } from "axios";
import { useClassroomStoreHook } from "../../hooks/useClassroomStore";
import ClassroomParticipantsHint from "../../components/classroom/classroomParticipantsHint/ClassroomParticipantsHint";

const ClassroomParticipantPage: React.FC = () => {
  const { classroomUuid } = useParams();
  const { classroomCollection } = useClassroomStoreHook();
  const classroom = classroomCollection?.classrooms.find(
    (classroomItem) => classroomItem.uuid === classroomUuid,
  );

  const [username, setUsername] = useState("");
  const [invitationAccessType, setInvitationAccessType] = useState<AccessType>(
    AccessType.Editor,
  );
  const { user } = useAuthHook();
  const [participantCollection, setParticipantCollection] =
    useState<ClassroomParticipantCollection>();
  const [errorMessage, setErrorMessage] = useState("");
  const [isError, setIsError] = useState(false);

  useEffect(() => {
    if (classroomUuid) {
      const fetchParticipants = async () => {
        try {
          const participantCollection =
            await getAllClassroomParticipants(classroomUuid);
          setParticipantCollection(participantCollection);
        } catch (error) {
          console.error("Error fetching participants:", error);
        }
      };

      fetchParticipants();
    }
  }, [classroomUuid]);

  const handleInvite = async () => {
    if (username.trim() && classroomUuid && participantCollection) {
      try {
        const cleanUsername = username.trim().replace(/^@/, "");

        const invitedUser = await createClassroomInvitation(
          classroomUuid,
          cleanUsername,
          invitationAccessType,
        );

        const updatedInvitees = [
          invitedUser,
          ...(participantCollection.invitees || []),
        ];
        setParticipantCollection({
          ...participantCollection,
          invitees: updatedInvitees,
        });

        setErrorMessage("");
        setIsError(false);
      } catch (error) {
        if (error instanceof AxiosError) {
          if (error.response?.status === 404) {
            setErrorMessage(
              "Пользователь с таким телеграм ником не зарегистрирован.",
            );
            setIsError(true);
          } else {
            setErrorMessage("Произошла ошибка. Попробуйте снова.");
            setIsError(true);
          }
        } else {
          setErrorMessage("Произошла неизвестная ошибка.");
          setIsError(true);
        }
      }
    }
  };

  const handleSelectChange = async (
    participant: ClassroomParticipant,
    newAccessType: string,
  ) => {
    if (!participantCollection || !classroomUuid) {
      return;
    }

    const updatedParticipant = await updateClassroomParticipant(
      classroomUuid,
      participant.uuid,
      newAccessType,
    );

    const updatedParticipants = participantCollection.participants.map((p) =>
      p.uuid === participant.uuid ? updatedParticipant : p,
    );

    setParticipantCollection({
      ...participantCollection,
      participants: updatedParticipants,
    });
  };

  const handleDeleteParticipant = async (participant: ClassroomParticipant) => {
    if (!participantCollection || !classroomUuid) {
      return;
    }

    await deleteClassroomParticipant(classroomUuid, participant.uuid);

    const updatedParticipants =
      participantCollection?.participants?.filter(
        (p) => p.uuid !== participant.uuid,
      ) ?? [];

    setParticipantCollection({
      ...participantCollection,
      participants: updatedParticipants,
    });
  };

  const handleDeleteInvitee = async (invitee: ClassroomInvitee) => {
    if (!participantCollection || !classroomUuid) {
      return;
    }

    await deleteClassroomInvitation(classroomUuid, invitee.invitationUuid);

    const updatedInvitees =
      participantCollection?.invitees?.filter((p) => p.uuid !== invitee.uuid) ??
      [];

    setParticipantCollection({
      ...participantCollection,
      invitees: updatedInvitees,
    });
  };

  const accessTypeOptions: string[] = Object.values(AccessType).filter(
    (accessType) => accessType !== "owner",
  );

  return (
    <div className="classroom-participant-page">
      {classroom && (
        <Header
          title={classroom.name + " classroom"}
          backLink={`/classroom/${classroomUuid}`}
        />
      )}
      <div className="form-container">
        <h3 className="participants-title">Participants</h3>
        {classroom && classroom.userAccessType === AccessType.Owner && (
          <div className="invitation-panel">
            <div style={{ position: "relative", width: "100%" }}>
              <input
                type="text"
                placeholder="@username"
                value={username}
                onChange={(e) => setUsername(e.target.value)}
                className={`input-field ${isError ? "error" : ""}`}
              />
              {isError && <div className="error-message">{errorMessage}</div>}
            </div>
            <select
              value={invitationAccessType}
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
          {participantCollection?.participants.map((participant) => (
            <div key={participant.uuid} className="participant-item">
              <div>
                <strong>{participant.name}</strong>{" "}
                {participant.name === user?.name && <span>(You)</span>}
              </div>

              {classroom && classroom.userAccessType === AccessType.Owner ? (
                participant.accessType === "owner" ? (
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

          {participantCollection?.participants.length === 1 && (
            <ClassroomParticipantsHint />
          )}

          {classroom &&
            classroom.userAccessType === AccessType.Owner &&
            participantCollection?.invitees.map((invitee) => (
              <div key={invitee.uuid} className="invitee-item">
                <div>
                  <strong>{invitee.name}</strong>{" "}
                  {invitee.name === user?.name && <span>(You)</span>}
                </div>
                <div className="participant-item__settings">
                  <p className="invitee-role">invitee</p>
                  <RxCross2 onClick={() => handleDeleteInvitee(invitee)} />
                </div>
              </div>
            ))}
        </div>
      </div>
    </div>
  );
};

export default ClassroomParticipantPage;
