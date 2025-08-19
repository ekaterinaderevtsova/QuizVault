const ClassroomParticipantsHint: React.FC = () => {
  return (
    <div className="message-notification empty-state">
      <h3>Add new participants here!</h3>

      <ul>
        <li>
          {" "}
          Enter their Telegram <strong>@username</strong>
        </li>
        <li> Select access level</li>
        <li> Click Invite 🚀</li>
      </ul>
    </div>
  );
};

export default ClassroomParticipantsHint;
