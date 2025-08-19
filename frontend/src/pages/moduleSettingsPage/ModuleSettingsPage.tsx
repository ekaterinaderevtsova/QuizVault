import { useEffect, useState } from "react";
import "./ModuleSettingsPage.css";
import { RxCross2 } from "react-icons/rx";
import { useNavigate, useParams } from "react-router-dom";
import { useClassroomStoreHook } from "../../hooks/useClassroomStore";

import { Check } from "lucide-react";
import { useModuleStoreHook } from "../../hooks/useModuleStore";
import { UpdateModulePayload } from "../../models/module";
import { deleteModule, updateModule } from "../../services/module";
import Modal from "../../components/modal/Modal";
import DeleteModuleForm from "../../components/module/deleteModuleForm/DeleteModuleForm";
import Header from "../../components/header/Header";
import { AccessType } from "../../models/classroomParticipant";

const ModuleSettingsPage: React.FC = () => {
  const { classroomUuid, moduleUuid } = useParams();
  const { moduleCollection, setModuleCollection, fetchModules } =
    useModuleStoreHook();
  const module = moduleCollection?.modules.find(
    (moduleItem) => moduleItem.uuid === moduleUuid,
  );
  const navigate = useNavigate();

  const { classroomCollection } = useClassroomStoreHook();
  const classroom = classroomCollection?.classrooms.find(
    (classroomItem) => classroomItem.uuid === classroomUuid,
  );

  const [isDeleteModalOpen, setIsDeleteModalOpen] = useState(false);
  const [name, setName] = useState("");

  useEffect(() => {
    if (!moduleCollection && classroomUuid) {
      fetchModules(classroomUuid);
    }
    if (module) {
      setName(module.name);
    }
  }, [moduleCollection, classroomUuid, module, fetchModules]);

  const handleSubmit = async () => {
    if (!name.trim()) {
      alert("Please fill in all fields");
      return;
    }

    if (module) {
      const updatedFields: UpdateModulePayload = {
        uuid: module.uuid,
        classroomUuid: module.classroomUuid,
      };

      if (module.name !== name) {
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
      }
    }
    navigate(`/classroom/${classroomUuid}/module/${moduleUuid}`);
  };

  const handleConfirmDelete = async () => {
    if (module) {
      await deleteModule(module);

      const updatedModules =
        moduleCollection?.modules?.filter(
          (Module) => Module.uuid !== module.uuid,
        ) ?? [];

      setModuleCollection({ ...moduleCollection, modules: updatedModules });
    }
    navigate(`/classroom/${classroomUuid}`);
  };

  const handleDeleteClick = () => {
    setIsDeleteModalOpen(true);
  };

  const handleCloseModal = () => {
    setIsDeleteModalOpen(false);
  };

  return (
    <div className="classroom-participant-page">
      {module && (
        <Header
          title={module.name + " module"}
          backLink={`/classroom/${classroomUuid}/module/${moduleUuid}`}
        />
      )}
      <h2 className="modal-title">Edit Module</h2>
      <div className="classroom-modal-form">
        <input
          disabled={classroom?.userAccessType === AccessType.Viewer}
          type="text"
          placeholder="Enter a module name"
          value={name}
          onChange={(e) => setName(e.target.value)}
          className="module-modal-input"
        />
        <button
          disabled={classroom?.userAccessType === AccessType.Viewer}
          onClick={handleSubmit}
          className="modal-submit-btn"
        >
          <Check size={20} />
          Update Module
        </button>
        {classroom && classroom?.userAccessType !== AccessType.Viewer && (
          <>
            <button onClick={handleDeleteClick} className="modal-delete-btn">
              <RxCross2 size={20} />
              Delete the module
            </button>
            <Modal isOpen={isDeleteModalOpen} onClose={handleCloseModal}>
              <DeleteModuleForm
                onClose={handleCloseModal}
                onConfirm={handleConfirmDelete}
                selectedModule={module}
              />
            </Modal>
          </>
        )}
      </div>
    </div>
  );
};

export default ModuleSettingsPage;
