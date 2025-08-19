import "./HomeHint.css";

const HomeHint: React.FC = () => {
  return (
    <div className="message-notification empty-state">
      <h3>👋 Welcome to Home page!</h3>
      <p>This is where all your Classrooms will be stored.</p>

      <ul>
        <li>
          <strong>Classrooms</strong> - Learning space where you can organize
          thematic module collections.
        </li>
      </ul>
      <p>Kick off your studying by creating your first classroom! 🚀</p>
    </div>
  );
};

export default HomeHint;
