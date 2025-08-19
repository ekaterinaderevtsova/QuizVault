import { Word } from "../../models/word";
import "./Card.css";

export interface CardProps {
  word: Word;
  isFlipped: boolean;
  setIsFlipped: React.Dispatch<React.SetStateAction<boolean>>;
}

const Card: React.FC<CardProps> = ({ word, isFlipped, setIsFlipped }) => {
  const handleFlipCard = () => {
    setIsFlipped((prev) => !prev);
  };

  return (
    <div
      className={`card ${isFlipped ? "flipped" : ""}`}
      onClick={handleFlipCard}
    >
      <div className="card-front">
        <h2>{word.word}</h2>
        <p>{word.example}</p>
      </div>
      <div className="card-back">
        <p>{word.definition}</p>
      </div>
    </div>
  );
};

export default Card;
