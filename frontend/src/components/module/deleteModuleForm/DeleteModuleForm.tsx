import "./DeleteModuleForm.css";
import { Module } from "../../../models/module";
import { Trash } from "lucide-react";

interface DeleteModuleFormProps {
  onClose: () => void;
  onConfirm: () => void;
  selectedModule: Module | undefined;
}

const DeleteModuleForm: React.FC<DeleteModuleFormProps> = ({
  onClose,
  onConfirm,
  selectedModule,
}) => {
  return (
    <>
      <h2 className="modal-title">Delete Module</h2>
      <p className="module-modal-message">
        Are you sure you want to delete the{" "}
        <strong>{selectedModule?.name}</strong>? This action cannot be undone.
      </p>

      <div className="module-modal-actions">
        <button onClick={onClose} className="module-modal-cancel-btn">
          Cancel
        </button>

        <button onClick={onConfirm} className="module-modal-delete-btn">
          <Trash size={20} /> Delete
        </button>
      </div>
    </>
  );
};

export default DeleteModuleForm;
