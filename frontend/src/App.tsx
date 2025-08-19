import "./App.css";
import { BrowserRouter as Router, Route, Routes } from "react-router-dom";
import { useEffect } from "react";
import Spinner from "./components/spinner/Spinner.tsx";
import { useClassroomStoreHook } from "./hooks/useClassroomStore.ts";
import { useAuthHook } from "./hooks/useAuthStore.ts";
import HomePage from "./pages/homePage/HomePage.tsx";
import ClassroomPage from "./pages/classroomPage/ClassroomPage.tsx";
import ModulePage from "./pages/modulePage/ModulePage.tsx";
import ClassroomParticipantPage from "./pages/classroomParticipantPage/ClassroomParticipantPage.tsx";
import CardPage from "./pages/cardPage/CardPage.tsx";
import ExercisePage from "./pages/exercisePage/ExercisePage.tsx";
import ClassroomSettingsPage from "./pages/classroomSettingsPage/ClassroomSettingsPage.tsx";
import ModuleSettingsPage from "./pages/moduleSettingsPage/ModuleSettingsPage.tsx";

function App() {
  const { initialize, isAuthenticated } = useAuthHook();
  const { fetchClassrooms, loading } = useClassroomStoreHook();

  useEffect(() => {
    initialize();
  }, [initialize]);

  useEffect(() => {
    if (isAuthenticated) {
      fetchClassrooms();
    }
  }, [isAuthenticated, fetchClassrooms]);

  if (loading) return <Spinner text="Loading app..." />;

  return (
    <Router>
      <Routes>
        <Route path="/" element={<HomePage />} />
        <Route path="/classroom/:classroomUuid">
          <Route index element={<ClassroomPage />} />
          <Route path="participants" element={<ClassroomParticipantPage />} />
          <Route path="settings" element={<ClassroomSettingsPage />} />
          <Route path="module/:moduleUuid">
            <Route index element={<ModulePage />} />
            <Route path="settings" element={<ModuleSettingsPage />} />
            <Route path="cards" element={<CardPage />} />
            <Route path="exercises" element={<ExercisePage />} />
          </Route>
        </Route>
      </Routes>
    </Router>
  );
}

export default App;
