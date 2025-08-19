import { Trash } from "lucide-react";
import "./DeleteClassroomForm.css";
import { Classroom } from "../../../models/classroom";

interface DeleteClassroomFormProps {
  onClose: () => void;
  onConfirm: () => void;
  selectedClassroom: Classroom | undefined;
}

const DeleteClassroomForm: React.FC<DeleteClassroomFormProps> = ({
  onClose,
  onConfirm,
  selectedClassroom,
}) => {
  return (
    <>
      <h2 className="modal-title">Delete Classroom</h2>

      <p className="classroom-modal-message">
        Are you sure you want to delete the classroom{" "}
        <strong>{selectedClassroom?.name}</strong>? This action cannot be
        undone.
      </p>

      <div className="classroom-modal-actions">
        <button onClick={onClose} className="classroom-modal-cancel-btn">
          Cancel
        </button>

        <button onClick={onConfirm} className="classroom-modal-delete-btn">
          <Trash size={20} /> Delete
        </button>
      </div>
    </>
  );
};

export default DeleteClassroomForm;
