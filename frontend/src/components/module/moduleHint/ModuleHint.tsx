import { Wand2 } from "lucide-react";

const ModuleHint: React.FC = () => {
  return (
    <div className="message-notification empty-state">
      <h3>📚 New Learning Module Started!</h3>
      <p>
        Enhance your vocabulary by adding new terms using the following format:
      </p>
      <ul>
        <li>
          <strong>Word</strong>
        </li>
        <li>
          <strong>Definition</strong>
        </li>
        <li>
          <strong>Example Sentence</strong>
        </li>
      </ul>
      <p>
        Use <Wand2 size={19} /> to let our AI instantly create definitions and
        examples for your words! ✨
      </p>
      <p>
        Once you've added words, practice them using the <strong>Cards</strong>{" "}
        and <strong>Exercises</strong> pages at the top of the screen! 🧠💡
      </p>
    </div>
  );
};

export default ModuleHint;
