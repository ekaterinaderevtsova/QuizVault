import { Link, useLocation } from "react-router-dom";
import { FaBook, FaDumbbell } from "react-icons/fa";
import "./Navbar.css";
import { PiCardsFill } from "react-icons/pi";

function Navbar() {
  const location = useLocation();
  return (
    <nav className="navbar">
      {/* <Link
        className={`navbar__item ${location.pathname === "/" ? "active" : ""}`}
        to="/"
        aria-label="Home"
      >
        <FaHome className="navbar__icon" />
        <span className="navbar__label">Home</span>
      </Link> */}
      <Link
        className={`navbar__item ${location.pathname === "/" ? "active" : ""}`}
        to="/"
        aria-label="Classroom"
      >
        <FaBook className="navbar__icon" />
        <span className="navbar__label">Classroom</span>
      </Link>
      {/* <Link
        className={`navbar__item ${location.pathname === "/" ? "active" : ""}`}
        to="/"
        aria-label="Modules"
      >
        <FaBook className="navbar__icon" />
        <span className="navbar__label">Modules</span>
      </Link> */}
      <Link
        className={`navbar__item ${
          location.pathname === "/cards" ? "active" : ""
        }`}
        to="/cards"
        aria-label="Cards"
      >
        <PiCardsFill className="navbar__icon" />
        <span className="navbar__label">Cards</span>
      </Link>
      <Link
        className={`navbar__item ${
          location.pathname === "/exercises" ? "active" : ""
        }`}
        to="/exercises"
        aria-label="Exercises"
      >
        <FaDumbbell className="navbar__icon" />
        <span className="navbar__label">Exercises</span>
      </Link>
    </nav>
  );
}

export default Navbar;
