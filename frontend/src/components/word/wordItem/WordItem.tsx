import { FaEdit, FaTrash, FaCopy } from "react-icons/fa";
import "./WordItem.css";
import { Word } from "../../../models/word";
import { AccessType } from "../../../models/classroomParticipant";
import { useEffect, useRef, useState } from "react";
import { MoreVertical } from "lucide-react";

interface WordItemProps {
  word: Word;
  userAccessType: string;
  onEditClick: (word: Word) => void;
  onDeleteClick: (word: Word) => void;
  onCopyClick: (word: Word) => void;
}

function WordItem({
  word,
  userAccessType,
  onEditClick,
  onDeleteClick,
  onCopyClick,
}: WordItemProps) {
  const [isMenuOpen, setIsMenuOpen] = useState(false);
  const menuRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    const handleClickOutside = (event: MouseEvent) => {
      if (menuRef.current && !menuRef.current.contains(event.target as Node)) {
        setIsMenuOpen(false);
      }
    };

    document.addEventListener("mousedown", handleClickOutside);
    return () => {
      document.removeEventListener("mousedown", handleClickOutside);
    };
  }, []);

  return (
    <div className="word-item">
      <div className="word-item__word-wrapper">
        <div className="word-item__word-info">
          <div className="word-item__word">{word.word}</div>
          <div className="word-item__word-type-wrapper">
            <div className="word-item__word-type">{word.type}</div>
          </div>
        </div>
        {userAccessType !== AccessType.Viewer && (
          <div className="word-item__actions" ref={menuRef}>
            <button
              className="word-item__menu-button"
              onClick={() => setIsMenuOpen(!isMenuOpen)}
              aria-label="Actions"
            >
              <MoreVertical size={20} color="black" />
            </button>
            {isMenuOpen && (
              <div className="word-item__menu">
                <button
                  className="word-item__menu-item"
                  onClick={() => {
                    onEditClick(word);
                    setIsMenuOpen(false);
                  }}
                >
                  <FaEdit size={14} />
                  <span>Edit</span>
                </button>
                <button
                  className="word-item__menu-item"
                  onClick={() => {
                    onCopyClick?.(word);
                    setIsMenuOpen(false);
                  }}
                >
                  <FaCopy size={14} />
                  <span>Copy</span>
                </button>
                <button
                  className="word-item__menu-item"
                  onClick={() => {
                    onDeleteClick(word);
                    setIsMenuOpen(false);
                  }}
                >
                  <FaTrash size={14} />
                  <span>Delete</span>
                </button>
              </div>
            )}
          </div>
        )}
      </div>
      <div className="word-item__example">{word.example}</div>
      <div className="word-item__definition">{word.definition}</div>
    </div>
  );
}

export default WordItem;
