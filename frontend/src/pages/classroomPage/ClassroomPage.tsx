import { useEffect, useState } from "react";
import CreateModuleForm from "../../components/module/createModuleForm/CreateModuleForm";
import Modal from "../../components/modal/Modal";
import "./ClassroomPage.css";
import { useNavigate, useParams } from "react-router-dom";
import { useModuleStoreHook } from "../../hooks/useModuleStore";
import Spinner from "../../components/spinner/Spinner";
import CreateButton from "../../components/createButton/CreateButton";
import Header from "../../components/header/Header";
import ModuleItem from "../../components/module/moduleItem/ModuleItem";
import { useClassroomStoreHook } from "../../hooks/useClassroomStore";
import { AccessType } from "../../models/classroomParticipant";
import ClassroomHint from "../../components/classroom/classroomHint/ClassroomHint";
import FindWordForm from "../../components/word/findWordForm/FindWordForm";

const ClassroomPage: React.FC = () => {
  const { classroomUuid } = useParams();
  const navigate = useNavigate();

  const { moduleCollection, loading, error, fetchModules } =
    useModuleStoreHook();

  const { classroomCollection } = useClassroomStoreHook();
  const classroom = classroomCollection?.classrooms.find(
    (classroomItem) => classroomItem.uuid === classroomUuid,
  );

  const [isCreateModalOpen, setIsCreateModalOpen] = useState(false);
  const [isFindModalOpen, setIsFindModalOpen] = useState(false);

  useEffect(() => {
    if (classroomUuid) {
      fetchModules(classroomUuid);
    }
  }, [classroomUuid, fetchModules]);

  if (loading) return <Spinner text="Loading modules..." />;
  if (error) return <div className="module-page">Error: {error}</div>;

  const handleSettingsClick = () => {
    navigate(`/classroom/${classroomUuid}/settings`);
  };

  const handleParticipantClick = () => {
    navigate(`/classroom/${classroomUuid}/participants`);
  };

  const handleOpenCreateModal = () => setIsCreateModalOpen(true);
  const handleOpenFindModal = () => setIsFindModalOpen(true);

  const handleCloseModal = () => {
    setIsCreateModalOpen(false);
    setIsFindModalOpen(false);
  };

  return (
    <div className="module-page">
      {classroom && (
        <Header
          title={classroom.name + " classroom"}
          backLink={`/`}
          onSearchClick={handleOpenFindModal}
          onParticipantClick={handleParticipantClick}
          onSettingsClick={handleSettingsClick}
        />
      )}
      <p className="module-title">Modules</p>
      {classroom?.userAccessType !== AccessType.Viewer && (
        <CreateButton
          title="Create a new module"
          onClick={handleOpenCreateModal}
        />
      )}
      <div className="module-list">
        {moduleCollection?.modules.length === 0 ? (
          <ClassroomHint />
        ) : (
          classroom &&
          moduleCollection?.modules.map((module) => (
            <ModuleItem key={module.uuid} module={module} />
          ))
        )}
      </div>

      {classroomUuid && (
        <Modal isOpen={isCreateModalOpen} onClose={handleCloseModal}>
          <CreateModuleForm
            onClose={handleCloseModal}
            classroomUuid={classroomUuid}
          />
        </Modal>
      )}

      <Modal isOpen={isFindModalOpen} onClose={handleCloseModal}>
        <FindWordForm />
      </Modal>
    </div>
  );
};

export default ClassroomPage;
