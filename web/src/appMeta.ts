export const APP_NAME = "Календарь звонков";

export const ROUTE_TITLES = {
  home: APP_NAME,
  book: `Запись на звонок — ${APP_NAME}`,
  organizer: `Кабинет организатора — ${APP_NAME}`,
  notFound: `Страница не найдена — ${APP_NAME}`,
} as const;

export function titleForPath(pathname: string): string {
  const normalized = pathname !== "/" ? pathname.replace(/\/+$/, "") : pathname;
  switch (normalized) {
    case "/":
      return ROUTE_TITLES.home;
    case "/book":
      return ROUTE_TITLES.book;
    case "/organizer":
      return ROUTE_TITLES.organizer;
    default:
      return ROUTE_TITLES.notFound;
  }
}
