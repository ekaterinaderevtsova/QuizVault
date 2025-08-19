import { Trash } from "lucide-react";
import "./LeaveClassroomForm.css";
import { Classroom } from "../../../models/classroom";

interface LeaveClassroomFormProps {
  onClose: () => void;
  onConfirm: () => void;
  selectedClassroom: Classroom | undefined;
}

const LeaveClassroomForm: React.FC<LeaveClassroomFormProps> = ({
  onClose,
  onConfirm,
  selectedClassroom,
}) => {
  return (
    <>
      <h2 className="modal-title">Leave Classroom</h2>

      <p className="classroom-modal-message">
        Are you sure you want to Leave the classroom{" "}
        <strong>{selectedClassroom?.name}</strong>? This action cannot be
        undone.
      </p>

      <div className="classroom-modal-actions">
        <button onClick={onClose} className="classroom-modal-cancel-btn">
          Cancel
        </button>

        <button onClick={onConfirm} className="classroom-modal-leave-btn">
          <Trash size={20} /> Leave
        </button>
      </div>
    </>
  );
};

export default LeaveClassroomForm;
