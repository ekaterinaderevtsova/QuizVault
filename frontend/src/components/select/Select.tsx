import React, { useState, useRef, useEffect } from "react";
import "./Select.css";

type SelectProps = {
  options: string[];
  value: string;
  onChange?: (selected: string) => void;
  placeholder?: string;
  disabled?: boolean; // New prop for disabling the component
};

const Select: React.FC<SelectProps> = ({
  options,
  value,
  onChange,
  placeholder = "Select an option",
  disabled = false, // Default to false
}) => {
  const [isOpen, setIsOpen] = useState<boolean>(false);
  const selectWrapperRef = useRef<HTMLDivElement>(null);

  const toggleOptions = () => {
    if (!disabled) {
      setIsOpen((prev) => !prev);
    }
  };

  const handleOptionClick = (option: string) => {
    if (!disabled) {
      setIsOpen(false);
      if (onChange) {
        onChange(option);
      }
    }
  };

  const handleClickOutside = (event: MouseEvent) => {
    if (
      selectWrapperRef.current &&
      !selectWrapperRef.current.contains(event.target as Node)
    ) {
      setIsOpen(false);
    }
  };

  useEffect(() => {
    document.addEventListener("mousedown", handleClickOutside);
    return () => {
      document.removeEventListener("mousedown", handleClickOutside);
    };
  }, []);

  function formatText(text: string) {
    const cleanedText = text.replace(/_/g, " ");
    return (
      cleanedText.charAt(0).toUpperCase() + cleanedText.slice(1).toLowerCase()
    );
  }

  return (
    <div
      className={`custom-select-wrapper ${disabled ? "disabled" : ""}`}
      ref={selectWrapperRef}
    >
      <div
        className="custom-select-selected"
        onClick={toggleOptions}
        tabIndex={disabled ? -1 : 0} // Remove tab focus when disabled
        style={{ cursor: disabled ? "not-allowed" : "pointer" }} // Visual indication
      >
        {value ? formatText(value) : placeholder}
      </div>
      {isOpen && !disabled && (
        <ul className="custom-select-options">
          {options.map((option) => (
            <li
              key={option}
              className="custom-select-option"
              onClick={() => handleOptionClick(option)}
            >
              {formatText(option)}
            </li>
          ))}
        </ul>
      )}
    </div>
  );
};

export default Select;
