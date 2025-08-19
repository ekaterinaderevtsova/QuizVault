import { Link } from "react-router-dom";
import "./ClassroomItem.css";
import { Classroom } from "../../../models/classroom";

export interface ClassroomItemProps {
  classroom: Classroom;
}

const ClassroomItem: React.FC<ClassroomItemProps> = ({ classroom }) => {
  return (
    <div className="classroom-item">
      <Link
        to={`/classroom/${classroom.uuid}`}
        state={{ classroom: classroom }}
        className="classroom-item__link"
      >
        <div className="classroom-item__content">
          <div className="classroom-item__icon">
            {classroom.name.charAt(0).toUpperCase()}
          </div>
          <div>
            <h2 className="classroom-item__title">{classroom.name}</h2>
            <div className="classroom-item__details">
              <span className="classroom-item__detail">{`Modules: ${classroom.moduleCount}`}</span>
              <span className="classroom-item__detail">{`Participants: ${classroom.participantCount}`}</span>
            </div>
          </div>
        </div>
      </Link>
    </div>
  );
};

export default ClassroomItem;
