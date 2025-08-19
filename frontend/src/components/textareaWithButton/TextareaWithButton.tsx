import React, { useState } from "react";
import { Wand2 } from "lucide-react";
import "./TextareaWithButton.css";

export interface TextareaWithButtonProps {
  value: string;
  setValue: React.Dispatch<React.SetStateAction<string>>;
  onGenerate: () => Promise<void>; // Считаем, что onGenerate возвращает Promise
  placeholder: string;
}

const TextareaWithButton: React.FC<TextareaWithButtonProps> = ({
  value,
  setValue,
  onGenerate,
  placeholder,
}) => {
  const [isLoading, setIsLoading] = useState(false);

  const handleGenerate = async () => {
    setIsLoading(true);
    try {
      await onGenerate();
    } finally {
      setIsLoading(false);
    }
  };

  return (
    <div className="input-group">
      <textarea
        placeholder={placeholder}
        value={value}
        onChange={(e) => setValue(e.target.value)}
        className="word-modal-input word-modal-textarea"
      />
      <button
        className="generate-btn"
        onClick={handleGenerate}
        disabled={isLoading}
      >
        <div className={`icon-container ${isLoading ? "loading" : ""}`}>
          <Wand2 size={19} />
        </div>
      </button>
    </div>
  );
};

export default TextareaWithButton;
