const ClassroomHint: React.FC = () => {
  return (
    <div className="message-notification empty-state">
      <h3>🎓 New classroom created!</h3>
      <p>A classroom consists of: </p>
      <ul>
        <li>
          <strong>Modules</strong> – Collections of words you can study.
        </li>
        <li>
          <strong>Participants</strong> – Members who can view and edit modules.
        </li>
      </ul>
      <p>Create your first module, add friends and start learning today!</p>
    </div>
  );
};

export default ClassroomHint;
