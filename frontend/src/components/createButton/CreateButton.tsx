import { FaPlus } from "react-icons/fa";
import "./CreateButton.css";

interface CreateButtonProps {
  title: string;
  onClick: () => void;
}

const CreateButton: React.FC<CreateButtonProps> = ({ onClick, title }) => {
  return (
    <button className="create-button" onClick={onClick}>
      <FaPlus className="create-icon" />
      {title}
    </button>
  );
};

export default CreateButton;
