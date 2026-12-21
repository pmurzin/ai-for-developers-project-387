import { Container } from "@mantine/core";
import { useEffect } from "react";
import { Route, Routes, useLocation } from "react-router";

import { titleForPath } from "./appMeta";
import { BookPage } from "./pages/BookPage";
import { HomePage } from "./pages/HomePage";
import { OrganizerPage } from "./pages/OrganizerPage";
import { PlaceholderPage } from "./pages/PlaceholderPage";

export function App() {
  const location = useLocation();
  const title = titleForPath(location.pathname);

  useEffect(() => {
    document.title = title;
  }, [title]);

  return (
    <Container size="sm" py="xl">
      <Routes>
        <Route path="/" element={<HomePage />} />
        <Route path="/book" element={<BookPage />} />
        <Route path="/organizer" element={<OrganizerPage />} />
        <Route path="*" element={<PlaceholderPage title="Страница не найдена" />} />
      </Routes>
    </Container>
  );
}
