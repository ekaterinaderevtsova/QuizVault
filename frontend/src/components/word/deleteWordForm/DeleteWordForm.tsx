import { Trash } from "lucide-react";
import "./DeleteWordForm.css";
import { useWordStoreHook } from "../../../hooks/useWordStore";
import { deleteWord } from "../../../services/word";
import { Word } from "../../../models/word";

interface DeleteWordFormProps {
  classroomUuid: string | undefined;
  onClose: () => void;
  selectedWord: Word | null;
}

const DeleteWordForm: React.FC<DeleteWordFormProps> = ({
  classroomUuid,
  onClose,
  selectedWord,
}) => {
  const { wordCollection, setWordCollection } = useWordStoreHook();

  const handleConfirmDelete = async () => {
    if (selectedWord && classroomUuid) {
      await deleteWord(classroomUuid, selectedWord.uuid);

      const updatedWords =
        wordCollection?.words?.filter(
          (word) => word.uuid !== selectedWord.uuid,
        ) ?? [];

      setWordCollection({ ...wordCollection, words: updatedWords });
    }
    onClose();
  };

  return (
    <>
      <h2 className="modal-title">Delete Word</h2>

      <p className="word-modal-message">
        Are you sure you want to delete the word{" "}
        <strong>{selectedWord?.word}</strong>? This action cannot be undone.
      </p>

      <div className="word-modal-actions">
        <button onClick={onClose} className="word-modal-cancel-btn">
          Cancel
        </button>

        <button onClick={handleConfirmDelete} className="word-modal-delete-btn">
          <Trash size={20} /> Delete
        </button>
      </div>
    </>
  );
};

export default DeleteWordForm;
