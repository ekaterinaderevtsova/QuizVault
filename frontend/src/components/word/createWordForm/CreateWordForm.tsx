import { useState } from "react";
import { Check } from "lucide-react";
import "./CreateWordForm.css";
import { Word, WordType } from "../../../models/word";
import {
  createWord,
  generateDefinition,
  generateExample,
} from "../../../services/word";
import { useWordStoreHook } from "../../../hooks/useWordStore";
import TextareaWithButton from "../../textareaWithButton/TextareaWithButton";
import { useModuleStoreHook } from "../../../hooks/useModuleStore";
import Select from "../../select/Select";

interface CreateWordFormProps {
  classroomUuid: string;
  onClose: () => void;
}

const CreateWordForm: React.FC<CreateWordFormProps> = ({
  classroomUuid,
  onClose,
}) => {
  const [word, setWord] = useState("");
  const [example, setExample] = useState("");
  const [definition, setDefinition] = useState("");
  const [type, setType] = useState<WordType>(WordType.Noun);

  const { moduleUuid, wordCollection, setWordCollection } = useWordStoreHook();
  const { moduleCollection, setModuleCollection } = useModuleStoreHook();

  const handleSubmit = async () => {
    if (!moduleUuid || !word.trim()) {
      alert("Please fill in all fields");
      return;
    }

    const newWord: Word = await createWord(classroomUuid, {
      moduleUuid: moduleUuid,
      word,
      example,
      definition,
      type,
    });

    const updatedWords = [newWord, ...(wordCollection?.words || [])];
    setWordCollection({ ...wordCollection, words: updatedWords });

    if (moduleCollection?.modules) {
      const updatedModules = moduleCollection.modules.map((module) => {
        if (module.uuid === moduleUuid) {
          return {
            ...module,
            wordCount: (module.wordCount || 0) + 1,
          };
        }
        return module;
      });

      setModuleCollection({ ...moduleCollection, modules: updatedModules });
    } else {
      console.error("Modules array is undefined");
    }

    setWord("");
    setExample("");
    setDefinition("");
    setType(WordType.Noun);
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
      <h2 className="modal-title">Create a new word</h2>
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
          Create word
        </button>
      </div>
    </>
  );
};

export default CreateWordForm;
