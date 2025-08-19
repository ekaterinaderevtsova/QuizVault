import { useState } from "react";
import { Check } from "lucide-react";
import "./CreateModuleForm.css";
import { Module } from "../../../models/module";
import { createModule } from "../../../services/module";
import { useModuleStoreHook } from "../../../hooks/useModuleStore";
import { useClassroomStoreHook } from "../../../hooks/useClassroomStore";

interface CreateModuleFormProps {
  onClose: () => void;
  classroomUuid: string;
}

const CreateModuleForm: React.FC<CreateModuleFormProps> = ({
  onClose,
  classroomUuid,
}) => {
  const [name, setName] = useState("");
  const { moduleCollection, setModuleCollection } = useModuleStoreHook();
  const { classroomCollection, setClassroomCollection } =
    useClassroomStoreHook();

  const handleSubmit = async () => {
    if (!classroomUuid || !name.trim()) {
      alert("Please fill in all fields");
      return;
    }

    const newModule: Module = await createModule(classroomUuid, name);
    const updatedWords = [newModule, ...(moduleCollection?.modules || [])];

    setModuleCollection({ ...moduleCollection, modules: updatedWords });

    if (classroomCollection?.classrooms) {
      const updatedClassrooms = classroomCollection.classrooms.map(
        (classroom) => {
          if (classroom.uuid === classroomUuid) {
            return {
              ...classroom,
              moduleCount: (classroom.moduleCount || 0) + 1,
            };
          }
          return classroom;
        },
      );

      setClassroomCollection({
        ...classroomCollection,
        classrooms: updatedClassrooms,
      });
    }

    setName("");
    onClose();
  };

  return (
    <>
      <h2 className="modal-title">Create a module</h2>
      <div className="module-modal-form">
        <input
          type="text"
          placeholder="Name"
          value={name}
          onChange={(e) => setName(e.target.value)}
          className="module-modal-input"
        />
        <button onClick={handleSubmit} className="modal-submit-btn">
          <Check size={20} />
          Create module
        </button>
      </div>
    </>
  );
};

export default CreateModuleForm;
