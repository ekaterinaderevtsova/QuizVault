import { useState, useEffect } from "react";
import { Classroom } from "../../../models/classroom";
import { Module } from "../../../models/module";
import Spinner from "../../spinner/Spinner";
import { Word } from "../../../models/word";
import { getAllModules } from "../../../services/module";
import { copyWord } from "../../../services/word";
import { useClassroomStoreHook } from "../../../hooks/useClassroomStore";
import { Check } from "lucide-react";

interface CopyWordFormProps {
  currentClassroomUuid: string | undefined;
  selectedWord: Word | null;
  onClose: () => void;
}

function CopyWordForm({
  currentClassroomUuid,
  selectedWord,
  onClose,
}: CopyWordFormProps) {
  const { classroomCollection } = useClassroomStoreHook();
  const [modules, setModules] = useState<Module[]>([]);

  const [selectedClassroom, setSelectedClassroom] = useState<Classroom | null>(
    null,
  );
  const [selectedModule, setSelectedModule] = useState<Module | null>(null);

  const [loadingModules, setLoadingModules] = useState(false);
  const [copying, setCopying] = useState(false);
  const [error, setError] = useState("");

  useEffect(() => {
    const fetchModules = async () => {
      if (selectedClassroom) {
        setLoadingModules(true);
        try {
          const allModules = await getAllModules(selectedClassroom.uuid);
          setModules(allModules.modules);
        } catch (error) {
          console.error("Error fetching modules:", error);
        } finally {
          setLoadingModules(false);
        }
      }
    };

    fetchModules();
  }, [selectedClassroom]);

  const handleClassroomChange = (e: React.ChangeEvent<HTMLSelectElement>) => {
    const classroom = classroomCollection?.classrooms.find(
      (c) => c.uuid === e.target.value,
    );
    setSelectedClassroom(classroom || null);
    setSelectedModule(null);
  };

  const handleModuleChange = (e: React.ChangeEvent<HTMLSelectElement>) => {
    const module = modules.find((m) => m.uuid === e.target.value);
    setSelectedModule(module || null);
  };

  const handleCopy = async () => {
    if (!selectedClassroom || !selectedWord || !selectedModule) {
      setError("Please select a classroom and module.");
      return;
    }

    setCopying(true);
    try {
      await copyWord(
        selectedClassroom.uuid,
        selectedModule.uuid,
        selectedWord.uuid,
      );
      onClose();
    } finally {
      setCopying(false);
    }
  };

  return (
    <>
      <h2 className="modal-title">Copy Word</h2>
      <div className="word-modal-form">
        <select
          className="word-modal-input"
          onChange={handleClassroomChange}
          value={selectedClassroom?.uuid}
        >
          <option value="">Select Classroom</option>
          {classroomCollection?.classrooms
            .filter((c) => c.uuid !== currentClassroomUuid)
            .map((c) => (
              <option key={c.uuid} value={c.uuid}>
                {c.name}
              </option>
            ))}
        </select>

        {selectedClassroom && (
          <div className="form-field">
            {loadingModules ? (
              <Spinner text="Loading modules..." />
            ) : modules.length === 0 ? (
              <p className="info-message">
                No modules available in this classroom.
              </p>
            ) : (
              <select
                className="word-modal-input"
                onChange={handleModuleChange}
                value={selectedModule?.uuid || ""}
              >
                <option value="">Select Module</option>
                {modules.map((m) => (
                  <option key={m.uuid} value={m.uuid}>
                    {m.name}
                  </option>
                ))}
              </select>
            )}
          </div>
        )}

        {error && <div className="error-message">{error}</div>}

        <button
          onClick={handleCopy}
          disabled={!selectedModule || copying}
          className="modal-submit-btn"
        >
          <Check size={20} />
          Copy
        </button>
      </div>
    </>
  );
}

export default CopyWordForm;
