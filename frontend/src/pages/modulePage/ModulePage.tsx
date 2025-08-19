import "./ModulePage.css";
import { useWordStoreHook } from "../../hooks/useWordStore";
import { useNavigate, useParams } from "react-router-dom";
import { useEffect, useState } from "react";
import Modal from "../../components/modal/Modal";
import CreateWordForm from "../../components/word/createWordForm/CreateWordForm";
import { Word } from "../../models/word";
import Spinner from "../../components/spinner/Spinner";
import Header from "../../components/header/Header";
import CreateButton from "../../components/createButton/CreateButton";
import WordItem from "../../components/word/wordItem/WordItem";
import EditWordForm from "../../components/word/editWordForm/EditWordForm";
import DeleteWordForm from "../../components/word/deleteWordForm/DeleteWordForm";
import { useModuleStoreHook } from "../../hooks/useModuleStore";
import { PiCardsFill } from "react-icons/pi";
import { FaPen } from "react-icons/fa";
import { useClassroomStoreHook } from "../../hooks/useClassroomStore";
import { AccessType } from "../../models/classroomParticipant";
import ModuleHint from "../../components/module/moduleHint/ModuleHint";

import CopyWordForm from "../../components/word/copyWordForm/CopyWordForm";

function ModulePage() {
  const { classroomUuid, moduleUuid } = useParams();

  const { classroomCollection } = useClassroomStoreHook();
  const classroom = classroomCollection?.classrooms.find(
    (classroomItem) => classroomItem.uuid === classroomUuid,
  );

  const { moduleCollection, fetchModules } = useModuleStoreHook();
  const module = moduleCollection?.modules.find(
    (moduleItem) => moduleItem.uuid === moduleUuid,
  );

  const navigate = useNavigate();

  const [isMessageModalOpen, setIsMessageModalOpen] = useState(false);

  const [isCreateModalOpen, setIsCreateModalOpen] = useState(false);
  const [isEditModalOpen, setIsEditModalOpen] = useState(false);
  const [isDeletionModalOpen, setIsDeletionModalOpen] = useState(false);
  const [isCopyModalOpen, setIsCopyModalOpen] = useState(false);
  const [selectedWord, setSelectedWord] = useState<Word | null>(null);
  // const [selectedCopyClassroom, setSelectedCopyClassroom] =
  //   useState<Classroom | null>(null);
  // const [selectedCopyModule, setSelectedCopyModule] = useState<Module | null>(
  //   null,
  // );

  const { wordCollection, loading, error, fetchWords } = useWordStoreHook();

  useEffect(() => {
    if (moduleUuid && classroomUuid) {
      fetchModules(classroomUuid);
      fetchWords(classroomUuid, moduleUuid);
    }
  }, [moduleUuid, classroomUuid, fetchModules, fetchWords]);

  if (loading) return <Spinner text="Loading words..." />;
  if (error) {
    console.error("ModulePage error:", error);
    return (
      <div className="word-page">
        <div className="error-notification">
          <h3>Something went wrong</h3>
          <p>Please try again later or contact support.</p>
        </div>
      </div>
    );
  }
  if (!classroom || !module) {
    return (
      <div className="word-page">
        <div className="error-notification">
          <h3>Content not found</h3>
          <p>The requested module or classroom does not exist.</p>
        </div>
      </div>
    );
  }

  const handleSettingsClick = () => {
    navigate(`/classroom/${classroomUuid}/module/${moduleUuid}/settings`);
  };

  const handleEditClick = (word: Word) => {
    setSelectedWord(word);
    setIsEditModalOpen(true);
  };

  const handleDeleteClick = (word: Word) => {
    setSelectedWord(word);
    setIsDeletionModalOpen(true);
  };

  const handleCopyClick = (word: Word) => {
    setSelectedWord(word);
    setIsCopyModalOpen(true);
  };

  const handleOpenModal = () => setIsCreateModalOpen(true);
  const handleCloseModal = () => {
    setSelectedWord(null);
    setIsCreateModalOpen(false);
    setIsEditModalOpen(false);
    setIsDeletionModalOpen(false);
    setIsCopyModalOpen(false);
    setIsMessageModalOpen(false);
  };

  const handleExercisesClick = () => {
    if (module && module.wordCount > 0) {
      navigate(
        `/classroom/${module.classroomUuid}/module/${module.uuid}/exercises`,
      );
    } else {
      setIsMessageModalOpen(true);
    }
  };

  const handleCardsClick = () => {
    if (module && module.wordCount > 0) {
      navigate(
        `/classroom/${module.classroomUuid}/module/${module.uuid}/cards`,
      );
    } else {
      setIsMessageModalOpen(true);
    }
  };

  return (
    <div className="word-page">
      {module && (
        <>
          <Header
            title={module.name + " module"}
            backLink={`/classroom/${classroomUuid}`}
            onSettingsClick={handleSettingsClick}
          />
          <div className="navigation-buttons">
            <button className="exercise-button" onClick={handleCardsClick}>
              <PiCardsFill size={20} className="create-icon" />
              Cards
            </button>
            <button className="exercise-button" onClick={handleExercisesClick}>
              <FaPen size={15} className="create-icon" />
              Exercises
            </button>
          </div>
        </>
      )}
      {classroom?.userAccessType !== AccessType.Viewer && (
        <CreateButton title="Create a new word" onClick={handleOpenModal} />
      )}
      <div className="word-list">
        {wordCollection?.words.length === 0 ? (
          <ModuleHint />
        ) : (
          classroom &&
          wordCollection?.words.map((word) => (
            <WordItem
              key={word.uuid}
              word={word}
              userAccessType={classroom?.userAccessType}
              onEditClick={handleEditClick}
              onDeleteClick={handleDeleteClick}
              onCopyClick={handleCopyClick}
            />
          ))
        )}
      </div>

      {classroomUuid && (
        <Modal isOpen={isCreateModalOpen} onClose={handleCloseModal}>
          <CreateWordForm
            classroomUuid={classroomUuid}
            onClose={handleCloseModal}
          />
        </Modal>
      )}

      <Modal isOpen={isMessageModalOpen} onClose={handleCloseModal}>
        <p className="info">
          Currently, this module contains no words. Please add them to make the
          cards and exercises available.
        </p>
      </Modal>

      <Modal isOpen={isCopyModalOpen} onClose={handleCloseModal}>
        <CopyWordForm
          currentClassroomUuid={classroomUuid}
          onClose={handleCloseModal}
          selectedWord={selectedWord}
        />
      </Modal>

      <Modal isOpen={isEditModalOpen} onClose={handleCloseModal}>
        <EditWordForm
          classroomUuid={classroomUuid}
          onClose={handleCloseModal}
          selectedWord={selectedWord}
        />
      </Modal>

      <Modal isOpen={isDeletionModalOpen} onClose={handleCloseModal}>
        <DeleteWordForm
          classroomUuid={classroomUuid}
          onClose={handleCloseModal}
          selectedWord={selectedWord}
        />
      </Modal>
    </div>
  );
}

export default ModulePage;
