import { useState } from "react";
import "./FindWordForm.css";
import { FoundWord } from "../../../models/word";
import { findWord } from "../../../services/word";
import { FoundWordItem } from "../foundWordItem/FoundWordItem";

const FindWordForm: React.FC = ({}) => {
  const [word, setWord] = useState("");
  const [foundWords, setFoundWords] = useState<FoundWord[]>([]);

  const onChangeFindWord = async (e: React.ChangeEvent<HTMLInputElement>) => {
    setWord(e.target.value);
    if (e.target.value) {
      const foundWordsResponse = await findWord(e.target.value);
      setFoundWords(foundWordsResponse.foundWords);
    } else {
      setFoundWords([]);
    }
  };

  return (
    <div className="find-word-form">
      <h2 className="find-word__title">Find the word</h2>
      <div className="find-word__input">
        <input
          type="text"
          placeholder="Enter the word"
          value={word}
          onChange={onChangeFindWord}
          className="word-modal-input"
        />
      </div>
      {foundWords.length > 0 && (
        <div className="find-word-results">
          {foundWords.map((word) => (
            <FoundWordItem key={word.uuid} foundWord={word} />
          ))}
        </div>
      )}
    </div>
  );
};

export default FindWordForm;
