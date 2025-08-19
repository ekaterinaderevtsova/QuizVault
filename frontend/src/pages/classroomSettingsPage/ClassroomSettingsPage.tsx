import { useEffect, useState } from "react";
import "./ClassroomSettingsPage.css";
import { RxCross2, RxExit } from "react-icons/rx";
import { useNavigate, useParams } from "react-router-dom";
import { useClassroomStoreHook } from "../../hooks/useClassroomStore";
import {
  Classroom,
  LevelType,
  UpdateClassroomPayload,
} from "../../models/classroom";
import {
  deleteClassroom,
  leaveClassroom,
  updateСlassroom,
} from "../../services/classroom";
import { Check } from "lucide-react";
import Select from "../../components/select/Select";
import Header from "../../components/header/Header";
import Modal from "../../components/modal/Modal";
import DeleteClassroomForm from "../../components/classroom/deleteClassroomForm/DeleteClassroomForm";
import LeaveClassroomForm from "../../components/classroom/leaveClassroomForm/LeaveClassroomForm";
import { AccessType } from "../../models/classroomParticipant";

const ClassroomSettingsPage: React.FC = () => {
  const { classroomUuid } = useParams();
  const { classroomCollection, setClassroomCollection } =
    useClassroomStoreHook();
  const classroom = classroomCollection?.classrooms.find(
    (classroomItem) => classroomItem.uuid === classroomUuid,
  );

  const [isLeaveModalOpen, setIsLeaveModalOpen] = useState(false);
  const [isDeleteModalOpen, setIsDeleteModalOpen] = useState(false);

  const navigate = useNavigate();

  const [name, setName] = useState("");
  const [level, setLevel] = useState<LevelType>(LevelType.A1);

  useEffect(() => {
    if (classroom) {
      setName(classroom.name);
      setLevel(classroom.level);
    }
  }, [classroom]);

  const handleSubmit = async () => {
    if (!name.trim()) {
      alert("Please fill in all fields");
      return;
    }

    if (classroom) {
      const updatedFields: UpdateClassroomPayload = {
        uuid: classroom.uuid,
      };

      if (classroom.name !== name) {
        updatedFields.name = name;
      }

      if (classroom.level !== level) {
        updatedFields.level = level;
      }

      if (updatedFields.name || updatedFields.level) {
        const updatedClassroom = await updateСlassroom(updatedFields);

        if (classroomCollection) {
          const updatedClassrooms = classroomCollection.classrooms.map(
            (classroom: Classroom) =>
              classroom.uuid === updatedClassroom.uuid
                ? updatedClassroom
                : classroom,
          );

          setClassroomCollection({
            ...classroomCollection,
            classrooms: updatedClassrooms,
          });
        }
      }
    }
    navigate(`/classroom/${classroomUuid}`);
  };

  const handleConfirmLeave = async () => {
    if (classroom) {
      await leaveClassroom(classroom.uuid);

      const updatedClassrooms =
        classroomCollection?.classrooms?.filter(
          (c) => c.uuid !== classroom.uuid,
        ) ?? [];

      setClassroomCollection({
        ...classroomCollection,
        classrooms: updatedClassrooms,
      });
    }

    navigate("/");
  };

  const handleConfirmDelete = async () => {
    if (classroom) {
      await deleteClassroom(classroom.uuid);

      const updatedClassrooms =
        classroomCollection?.classrooms?.filter(
          (c) => c.uuid !== classroom.uuid,
        ) ?? [];

      setClassroomCollection({
        ...classroomCollection,
        classrooms: updatedClassrooms,
      });
    }

    navigate("/");
  };

  const handleLeaveClick = () => {
    setIsLeaveModalOpen(true);
  };

  const handleDeleteClick = () => {
    setIsDeleteModalOpen(true);
  };

  const handleCloseModal = () => {
    setIsLeaveModalOpen(false);
    setIsDeleteModalOpen(false);
  };

  const levelTypeOptions: string[] = Object.values(LevelType);

  return (
    <div className="classroom-participant-page">
      {classroom && (
        <Header
          title={classroom.name + " classroom"}
          backLink={`/classroom/${classroomUuid}`}
        />
      )}
      <h2 className="modal-title">Edit Classroom</h2>
      <div className="classroom-modal-form">
        <input
          disabled={classroom?.userAccessType !== AccessType.Owner}
          type="text"
          placeholder="Enter classroom name"
          value={name}
          onChange={(e) => setName(e.target.value)}
          className="classroom-modal-input"
        />
        <Select
          disabled={classroom?.userAccessType !== AccessType.Owner}
          value={level}
          options={levelTypeOptions}
          onChange={(option) => setLevel(option as LevelType)}
          placeholder="Choose a level"
        />
        <button
          disabled={classroom?.userAccessType !== AccessType.Owner}
          onClick={handleSubmit}
          className="modal-submit-btn"
        >
          <Check size={20} />
          Update Classroom
        </button>
        {classroom && classroom?.userAccessType === AccessType.Owner ? (
          <button onClick={handleDeleteClick} className="modal-delete-btn">
            <RxCross2 size={20} />
            Delete the classroom
          </button>
        ) : (
          <button onClick={handleLeaveClick} className="modal-leave-btn">
            <RxExit size={20} />
            Leave the classroom
          </button>
        )}
      </div>
      <Modal isOpen={isLeaveModalOpen} onClose={handleCloseModal}>
        <LeaveClassroomForm
          onClose={handleCloseModal}
          selectedClassroom={classroom}
          onConfirm={handleConfirmLeave}
        />
      </Modal>

      <Modal isOpen={isDeleteModalOpen} onClose={handleCloseModal}>
        <DeleteClassroomForm
          onClose={handleCloseModal}
          selectedClassroom={classroom}
          onConfirm={handleConfirmDelete}
        />
      </Modal>
    </div>
  );
};

export default ClassroomSettingsPage;
