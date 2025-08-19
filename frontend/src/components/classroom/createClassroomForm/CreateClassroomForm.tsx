import { useState } from "react";
import { Check } from "lucide-react";
import "./CreateClassroomForm.css";
import { useClassroomStoreHook } from "../../../hooks/useClassroomStore";
import { Classroom, LevelType } from "../../../models/classroom";
import { createClassroom } from "../../../services/classroom";
import Select from "../../select/Select";

interface CreateClassroomFormProps {
  onClose: () => void;
}

const CreateClassroomForm: React.FC<CreateClassroomFormProps> = ({
  onClose,
}) => {
  const [name, setName] = useState("");
  const [level, setLevel] = useState<LevelType>(LevelType.A1);
  const { classroomCollection, setClassroomCollection } =
    useClassroomStoreHook();

  const handleSubmit = async () => {
    if (name.trim()) {
      const newClassroom: Classroom = await createClassroom(name, level);

      const updatedWords = [
        newClassroom,
        ...(classroomCollection?.classrooms || []),
      ];

      setClassroomCollection({
        ...classroomCollection,
        classrooms: updatedWords,
      });

      setName("");
      setLevel(LevelType.A1);
      onClose();
    } else {
      alert("Please fill in all fields");
    }
  };

  const levelTypeOptions: string[] = Object.values(LevelType);

  return (
    <>
      <h2 className="modal-title">Create a classroom</h2>
      <div className="classroom-modal-form">
        <input
          type="text"
          placeholder="Name"
          value={name}
          onChange={(e) => setName(e.target.value)}
          className="classroom-modal-input"
        />
        <Select
          value={level}
          options={levelTypeOptions}
          onChange={(option) => setLevel(option as LevelType)}
          placeholder="Choose a level"
        />
        <button onClick={handleSubmit} className="modal-submit-btn">
          <Check size={20} />
          Create Classroom
        </button>
      </div>
    </>
  );
};

export default CreateClassroomForm;
