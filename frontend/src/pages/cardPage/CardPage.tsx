import { useEffect, useState } from "react";
import "./CardPage.css";
import { useWordStoreHook } from "../../hooks/useWordStore";
import Spinner from "../../components/spinner/Spinner";
import Card from "../../components/card/Card";
import Header from "../../components/header/Header";
import { useParams } from "react-router-dom";
import { useModuleStoreHook } from "../../hooks/useModuleStore";
import { Word } from "../../models/word";
import { Shuffle } from "lucide-react";

function CardPage() {
  const { classroomUuid, moduleUuid } = useParams();

  const { moduleCollection, fetchModules } = useModuleStoreHook();
  const module = moduleCollection?.modules.find(
    (moduleItem) => moduleItem.uuid === moduleUuid,
  );

  const [currentCardIndex, setCurrentCardIndex] = useState(0);
  const [shuffledWords, setShuffledWords] = useState<Word[] | null>(null);
  const [isFlipped, setIsFlipped] = useState(false);

  const { loading, wordCollection, fetchWords } = useWordStoreHook();

  const shuffleWords = (words: Word[]) => {
    const shuffled = [...words];
    for (let i = shuffled.length - 1; i > 0; i--) {
      const j = Math.floor(Math.random() * (i + 1));
      [shuffled[i], shuffled[j]] = [shuffled[j], shuffled[i]];
    }
    return shuffled;
  };

  const handleNextCard = () => {
    if (!shuffledWords || shuffledWords.length === 0) return;
    setIsFlipped(false);
    setCurrentCardIndex((prev) => (prev + 1) % shuffledWords.length);
  };

  const handleShuffleCards = () => {
    if (!wordCollection?.words || wordCollection.words.length === 0) return;
    const words = shuffleWords(wordCollection.words);
    setShuffledWords(words);
    setIsFlipped(false);
    setCurrentCardIndex(0);
  };

  const handlePreviousCard = () => {
    if (!shuffledWords || shuffledWords.length === 0) return;
    setIsFlipped(false);
    setCurrentCardIndex(
      (prev) => (prev - 1 + shuffledWords.length) % shuffledWords.length,
    );
  };

  useEffect(() => {
    if (!moduleCollection && classroomUuid) {
      fetchModules(classroomUuid);
    }
    if (!wordCollection && moduleCollection && moduleUuid && classroomUuid) {
      fetchWords(classroomUuid, moduleUuid);
    }

    if (
      wordCollection &&
      moduleCollection &&
      wordCollection?.words?.length > 0
    ) {
      setShuffledWords(shuffleWords(wordCollection.words));
    }
  }, [
    moduleUuid,
    classroomUuid,
    moduleCollection,
    wordCollection,
    fetchModules,
    fetchWords,
  ]);

  return (
    <div className="card-page">
      {module && (
        <Header
          title={module.name}
          backLink={`/classroom/${classroomUuid}/module/${moduleUuid}`}
        />
      )}
      <h1>Cards</h1>
      <div className="exercise-settings__wrapper"></div>
      {loading ? (
        <Spinner text="Loading cards..." />
      ) : (
        shuffledWords &&
        shuffledWords.length && (
          <div className="card-container">
            <Card
              word={shuffledWords[currentCardIndex]}
              // currentCardIndex={currentCardIndex}
              isFlipped={isFlipped}
              setIsFlipped={setIsFlipped}
            />
            <div className="card-navigation">
              <button
                className="nav-btn"
                onClick={handlePreviousCard}
                disabled={shuffledWords.length <= 1}
              >
                Previous
              </button>
              <button
                className="shuffle-btn"
                onClick={handleShuffleCards}
                disabled={shuffledWords.length <= 1}
              >
                <Shuffle size={20} />
              </button>
              <button
                className="nav-btn"
                onClick={handleNextCard}
                disabled={shuffledWords.length <= 1}
              >
                Next
              </button>
            </div>
          </div>
        )
      )}
    </div>
  );
}

export default CardPage;
