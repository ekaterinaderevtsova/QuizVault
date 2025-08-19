import { useEffect, useState } from "react";
import { Check } from "lucide-react";
import "./EditModuleForm.css";
import { Module } from "../../../models/module";
import { updateModule } from "../../../services/module";
import { useModuleStoreHook } from "../../../hooks/useModuleStore";

interface EditModuleFormProps {
  onClose: () => void;
  selectedModule: Module | null;
}

const EditModuleForm: React.FC<EditModuleFormProps> = ({
  onClose,
  selectedModule,
}) => {
  const [name, setName] = useState("");
  const { moduleCollection, setModuleCollection } = useModuleStoreHook();

  useEffect(() => {
    if (selectedModule) {
      setName(selectedModule.name);
    }
  }, [selectedModule]);

  const handleConfirmEdit = async (module: Module) => {
    if (selectedModule) {
      const updatedModule = await updateModule(module);

      if (moduleCollection) {
        const updatedWords = moduleCollection.modules.map((module: Module) =>
          module.uuid === updatedModule.uuid ? updatedModule : module,
        );

        setModuleCollection({ ...moduleCollection, modules: updatedWords });
      }
      onClose();
    }
  };

  const handleSubmit = () => {
    if (name.trim()) {
      if (selectedModule) {
        handleConfirmEdit({
          ...selectedModule,
          name,
        });
      }

      onClose();
    } else {
      alert("Please fill in all fields");
    }
  };

  return (
    <>
      <h2 className="modal-title">Edit Module</h2>

      <div className="module-modal-form">
        <input
          type="text"
          placeholder="Module"
          value={name}
          onChange={(e) => setName(e.target.value)}
          className="module-modal-input"
        />

        <button onClick={handleSubmit} className="modal-submit-btn">
          <Check size={20} />
          Update Word
        </button>
      </div>
    </>
  );
};

export default EditModuleForm;
