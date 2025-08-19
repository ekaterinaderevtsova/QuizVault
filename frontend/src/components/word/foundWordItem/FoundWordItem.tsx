import { useNavigate } from "react-router-dom";
import "./FoundWordItem.css";
import { FoundWord } from "../../../models/word";

interface FoundWordItemProps {
  foundWord: FoundWord;
}

export const FoundWordItem = ({ foundWord }: FoundWordItemProps) => {
  const navigate = useNavigate();

  return (
    <div
      className="found-word-item"
      onClick={() =>
        navigate(
          `/classroom/${foundWord.classroomUuid}/module/${foundWord.moduleUuid}`,
        )
      }
    >
      <div className="word-content">
        <div className="main-word">{foundWord.word}</div>
        <div className="meta-info">
          <span>{foundWord.classroomName}</span>
          <span>{foundWord.moduleName}</span>
          <span>{foundWord.type}</span>
        </div>
      </div>
    </div>
  );
};
