import { useEffect, useState } from "react";
import { Check } from "lucide-react";
import "./ModuleSettingsForm.css";
import { RxCross2 } from "react-icons/rx";
import { useNavigate } from "react-router-dom";
import { Module, UpdateModulePayload } from "../../../models/module";
import { deleteModule, updateModule } from "../../../services/module";
import { useModuleStoreHook } from "../../../hooks/useModuleStore";
import { useClassroomStoreHook } from "../../../hooks/useClassroomStore";
import { AccessType } from "../../../models/classroomParticipant";

interface ModuleSettingsFormProps {
  onClose: () => void;
  selectedModule: Module | undefined;
}

const ModuleSettingsForm: React.FC<ModuleSettingsFormProps> = ({
  onClose,
  selectedModule,
}) => {
  const navigate = useNavigate();

  const { classroomCollection } = useClassroomStoreHook();
  const classroom = classroomCollection?.classrooms.find(
    (classroomItem) => classroomItem.uuid === selectedModule?.classroomUuid,
  );

  const [name, setName] = useState("");
  const { moduleCollection, setModuleCollection } = useModuleStoreHook();

  useEffect(() => {
    if (selectedModule) {
      setName(selectedModule.name);
    }
  }, [selectedModule]);

  const handleSubmit = async () => {
    if (!name.trim()) {
      alert("Please fill in all fields");
      return;
    }

    if (selectedModule) {
      const updatedFields: UpdateModulePayload = {
        uuid: selectedModule.uuid,
        classroomUuid: selectedModule.classroomUuid,
      };

      if (selectedModule.name !== name) {
        updatedFields.name = name;
      }

      if (updatedFields.name) {
        const updatedModule = await updateModule(updatedFields);

        if (moduleCollection) {
          const updatedModules = moduleCollection.modules.map((module) =>
            module.uuid === updatedModule.uuid ? updatedModule : module,
          );

          setModuleCollection({
            ...moduleCollection,
            modules: updatedModules,
          });
        } else {
          setModuleCollection({
            modules: [updatedModule],
          });
        }

        onClose();
      }
    }
  };

  const handleConfirmDelete = async () => {
    if (selectedModule) {
      await deleteModule(selectedModule);

      const updatedModules =
        moduleCollection?.modules?.filter(
          (module) => module.uuid !== selectedModule.uuid,
        ) ?? [];

      setModuleCollection({
        ...moduleCollection,
        modules: updatedModules,
      });
    }
    onClose();
    navigate("/");
  };

  return (
    <>
      <h2 className="modal-title">Edit Module</h2>
      <div className="classroom-modal-form">
        <input
          disabled={classroom?.userAccessType !== AccessType.Owner}
          type="text"
          placeholder="Enter a module name"
          value={name}
          onChange={(e) => setName(e.target.value)}
          className="module-modal-input"
        />
        <button
          disabled={classroom?.userAccessType !== AccessType.Owner}
          onClick={handleSubmit}
          className="modal-submit-btn"
        >
          <Check size={20} />
          Update Module
        </button>
        {classroom && classroom?.userAccessType === AccessType.Owner && (
          <button onClick={handleConfirmDelete} className="modal-delete-btn">
            <RxCross2 size={20} />
            Delete the classroom
          </button>
        )}
      </div>
    </>
  );
};

export default ModuleSettingsForm;
