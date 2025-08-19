import React from "react";
import { useNavigate } from "react-router-dom";
import "./Header.css";
import { MdArrowBackIos } from "react-icons/md";
import { FiSettings, FiShare } from "react-icons/fi";
import { IoSearch } from "react-icons/io5";

export interface HeaderProps {
  backLink: string;
  title: string;
  onSearchClick?: () => void;
  onParticipantClick?: () => void;
  onSettingsClick?: () => void;
}

const Header: React.FC<HeaderProps> = ({
  backLink,
  title,
  onSearchClick,
  onParticipantClick,
  onSettingsClick,
}) => {
  const navigate = useNavigate();

  const handleBackClick = () => {
    navigate(backLink);
  };

  return (
    <header className="header-container">
      <button
        className="back-button"
        onClick={handleBackClick}
        aria-label="Go back"
      >
        <MdArrowBackIos />
      </button>
      <h1 className="header-title">{title} </h1>
      <div className="header-icons">
        {onSearchClick && (
          <IoSearch
            className="header-icon"
            title="Search"
            onClick={onSearchClick}
          />
        )}
        {onParticipantClick && (
          <FiShare
            className="header-icon"
            title="Users"
            onClick={onParticipantClick}
          />
        )}
        {onSettingsClick && (
          <FiSettings
            className="header-icon"
            title="Settings"
            onClick={onSettingsClick}
          />
        )}
      </div>
    </header>
  );
};

export default Header;
