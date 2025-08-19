import { useEffect, useState } from "react";
import { Check } from "lucide-react";
import "./EditWordForm.css";
import { UpdateWordPayload, Word, WordType } from "../../../models/word";
import { useWordStoreHook } from "../../../hooks/useWordStore";
import {
  generateDefinition,
  generateExample,
  updateWord,
} from "../../../services/word";
import TextareaWithButton from "../../textareaWithButton/TextareaWithButton";
import Select from "../../select/Select";

interface EditWordFormProps {
  classroomUuid: string | undefined;
  onClose: () => void;
  selectedWord: Word | null;
}

const EditWordForm: React.FC<EditWordFormProps> = ({
  classroomUuid,
  onClose,
  selectedWord,
}) => {
  const [word, setWord] = useState("");
  const [example, setExample] = useState("");
  const [definition, setDefinition] = useState("");
  const [type, setType] = useState<WordType>(WordType.Noun);

  const { setWordCollection } = useWordStoreHook();

  useEffect(() => {
    if (selectedWord) {
      setWord(selectedWord.word);
      setExample(selectedWord.example);
      setDefinition(selectedWord.definition);
      setType(selectedWord.type);
    }
  }, [selectedWord]);

  const handleSubmit = async () => {
    if (!word.trim()) {
      alert("Please fill in all fields");
      return;
    }

    if (selectedWord && classroomUuid) {
      const updatedFields: UpdateWordPayload = {
        uuid: selectedWord.uuid,
      };

      if (selectedWord.word !== word) {
        updatedFields.word = word;
      }

      if (selectedWord.type !== type) {
        updatedFields.type = type;
      }

      if (selectedWord.example !== example) {
        updatedFields.example = example;
      }

      if (selectedWord.definition !== definition) {
        updatedFields.definition = definition;
      }

      if (
        updatedFields.word ||
        updatedFields.example ||
        updatedFields.definition ||
        updatedFields.type
      ) {
        const updatedWord = await updateWord(classroomUuid, updatedFields);

        setWordCollection((prevWordCollection) => {
          if (!prevWordCollection?.words) {
            return { ...prevWordCollection, words: [updatedWord] };
          }

          const updatedWords = prevWordCollection.words.map((wordItem) =>
            wordItem.uuid === updatedWord.uuid ? updatedWord : wordItem,
          );

          return { ...prevWordCollection, words: updatedWords };
        });
      }
    }
    onClose();
  };

  const handleGenerateExample = async () => {
    if (!classroomUuid) {
      return;
    }
    if (!word || !type) {
      alert("Please fill in the word field and choose the word type!");
      return;
    }
    const response = await generateExample(classroomUuid, word, type);
    setExample(response.example);
  };

  const handleGenerateDefinition = async () => {
    if (!classroomUuid) {
      return;
    }
    if (!word || !type) {
      alert("Please fill in the word field and choose the word type!");
      return;
    }
    const response = await generateDefinition(classroomUuid, word, type);
    setDefinition(response.definition);
  };

  const wordTypeOptions: string[] = Object.values(WordType);

  return (
    <>
      <h2 className="modal-title">Edit Word</h2>
      <div className="word-modal-form">
        <input
          type="text"
          placeholder="Word"
          value={word}
          onChange={(e) => setWord(e.target.value)}
          className="word-modal-input"
        />
        <Select
          value={type}
          options={wordTypeOptions}
          onChange={(option) => setType(option as WordType)}
          placeholder="Choose a type"
        />
        <TextareaWithButton
          value={example}
          setValue={setExample}
          onGenerate={handleGenerateExample}
          placeholder="Enter an example"
        />
        <TextareaWithButton
          value={definition}
          setValue={setDefinition}
          onGenerate={handleGenerateDefinition}
          placeholder="Enter a definition"
        />
        <button onClick={handleSubmit} className="modal-submit-btn">
          <Check size={20} />
          Update Word
        </button>
      </div>
    </>
  );
};

export default EditWordForm;
