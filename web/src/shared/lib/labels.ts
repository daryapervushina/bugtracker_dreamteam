export const statuses: Record<string, string> = {
  QUEUED: "В очереди",
  IN_PROGRESS: "В работе",
  IN_REVIEW: "На проверке",
  RETURNED: "На доработке",
  CLOSED: "Закрыт",
};

export const priorities: Record<string, string> = {
  CRITICAL: "Критический",
  HIGH: "Высокий",
  MEDIUM: "Средний",
  LOW: "Низкий",
};

export const roles: Record<string, string> = { TESTER: "Тестировщик", DEVELOPER: "Разработчик" };

export const timingLabels: Record<string, string> = {
  FIRST_ON_TIME: "Первая передача в срок",
  FIRST_LATE: "Первая передача с опозданием",
  FIRST_WITHOUT_DEADLINE: "Без планового срока",
  NOT_APPLICABLE: "Повторная передача",
};

export const eventLabels: Record<string, string> = {
  "ticket.created": "Баг зарегистрирован",
  "ticket.edit": "Описание и план обновлены",
  "ticket.assign": "Исполнитель изменён",
  "ticket.reviewer": "Проверяющий изменён",
  "ticket.start": "Работа начата",
  "ticket.submit": "Исправление передано на проверку",
  "ticket.review": "Проверка завершена",
  "ticket.reopen": "Тикет переоткрыт",
  "ticket.release": "Релиз опубликован",
};
