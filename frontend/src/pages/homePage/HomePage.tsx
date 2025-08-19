import { useState } from "react";
import ClassroomItem from "../../components/classroom/classroomItem/ClassroomItem";
import CreateClassroomForm from "../../components/classroom/createClassroomForm/CreateClassroomForm";
import CreateButton from "../../components/createButton/CreateButton";
import HomeHint from "../../components/homeHint/HomeHint";
import Modal from "../../components/modal/Modal";
import { useAuthHook } from "../../hooks/useAuthStore";
import { useClassroomStoreHook } from "../../hooks/useClassroomStore";
import "./HomePage.css";
import FindWordForm from "../../components/word/findWordForm/FindWordForm";
import { IoSearch } from "react-icons/io5";

const HomePage: React.FC = () => {
  const { user } = useAuthHook();
  const { classroomCollection } = useClassroomStoreHook();
  const [isCreateModalOpen, setIsCreateModalOpen] = useState(false);
  const [isFindModalOpen, setIsFindModalOpen] = useState(false);

  const handleOpenModal = () => setIsCreateModalOpen(true);
  const handleCloseModal = () => {
    setIsCreateModalOpen(false);
    setIsFindModalOpen(false);
  };

  return (
    <div className="classroom-page">
      <div className="classroom__header">
        <h2 className="classroom__header-title">Hi, {user?.name}!</h2>
        <div className="classroom__search">
          <IoSearch
            className="header-icon"
            title="Search"
            onClick={() => setIsFindModalOpen(true)}
          />
        </div>
      </div>
      <p className="classroom__title2">Your classrooms</p>
      <CreateButton
        title={"Create a new classroom"}
        onClick={handleOpenModal}
      />
      <div className="classroom-list">
        {classroomCollection?.classrooms.length === 0 ? (
          <HomeHint />
        ) : (
          classroomCollection?.classrooms.map((classroom) => (
            <ClassroomItem key={classroom.uuid} classroom={classroom} />
          ))
        )}
      </div>
      <Modal isOpen={isCreateModalOpen} onClose={handleCloseModal}>
        <CreateClassroomForm onClose={handleCloseModal} />
      </Modal>
      <Modal isOpen={isFindModalOpen} onClose={handleCloseModal}>
        <FindWordForm />
      </Modal>
    </div>
  );
};

export default HomePage;
