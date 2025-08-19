// import { FaEdit, FaTrash } from "react-icons/fa";
import { Link } from "react-router-dom";
import "./ModuleItem.css";
import { Module } from "../../../models/module";

export interface ModuleItemProps {
  module: Module;
}

const ModuleItem: React.FC<ModuleItemProps> = ({ module }) => {
  return (
    <div className="module-item">
      <Link
        to={`/classroom/${module.classroomUuid}/module/${module.uuid}`}
        className="module-item__content"
      >
        <h2 className="module-item__title">{module.name}</h2>
        <span className="module-item__word-count">{`Words: ${module.wordCount}`}</span>
      </Link>
    </div>
  );
};

export default ModuleItem;
