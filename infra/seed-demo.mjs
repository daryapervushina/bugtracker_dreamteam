import { createHash } from "node:crypto";

const password = process.env.DEMO_PASSWORD;
const guest = process.env.DEMO_MEMBER_EMAIL?.trim().toLowerCase();
if (!password || [...password].length < 12 || [...password].length > 128) {
  throw new Error("Укажите DEMO_PASSWORD длиной от 12 до 128 символов.");
}

const accounts = {
  owner: { name: "Анна Белова", email: "anna@example.test" },
  developer: { name: "Илья Соколов", email: "ilya@example.test" },
  tester: { name: "Мария Орлова", email: "maria@example.test" },
};

const teams = [
  {
    key: "store",
    name: "Демо · Интернет-магазин",
    projects: [
      {
        key: "catalog",
        name: "Каталог товаров",
        description: "Поиск, фильтрация и карточки товаров.",
        tickets: [
          {
            title: "Сортировка сбрасывается после перехода на вторую страницу",
            priority: "HIGH",
            steps: ["Открыть каталог.", "Выбрать сортировку по цене.", "Открыть вторую страницу."],
            expected_result: "На второй странице сохраняется сортировка по цене.",
            actual_result: "Включается сортировка по умолчанию.",
            start: true,
            files: [
              [
                "test-accounts.txt",
                "Тестовые учётные записи каталога\n\nПокупатель: buyer@example.test\nПароль: BuyerDemo2026!\n\nМенеджер: manager@example.test\nПароль: ManagerDemo2026!\n",
              ],
              [
                "repro-steps.txt",
                "1. Открыть каталог.\n2. Выбрать «Сначала дешевле».\n3. Перейти на вторую страницу.\n",
              ],
              [
                "test-notes.txt",
                "На первой странице цена отсортирована по возрастанию.\nПри переходе на вторую страницу выбранная сортировка сбрасывается.\n",
              ],
            ],
          },
          {
            title: "Пустая подборка показывает заготовки карточек",
            priority: "LOW",
            steps: ["Открыть каталог.", "Выбрать фильтры без подходящих товаров."],
            expected_result: "Появляется сообщение «Товары не найдены».",
            actual_result: "Видны заготовки карточек без текста.",
          },
        ],
      },
      {
        key: "checkout",
        name: "Оформление заказа",
        description: "Корзина, промокоды и оплата.",
        tickets: [
          {
            title: "Двойное нажатие на кнопку оплаты создаёт два заказа",
            priority: "CRITICAL",
            steps: ["Добавить товар в корзину.", "Дважды быстро нажать «Оплатить»."],
            expected_result: "Создаётся один заказ.",
            actual_result: "В истории видны два заказа с одинаковым составом.",
            start: true,
          },
          {
            title: "После удаления промокода не обновляется итоговая сумма",
            priority: "MEDIUM",
            steps: ["Применить промокод в корзине.", "Удалить промокод."],
            expected_result: "Итоговая сумма пересчитывается сразу.",
            actual_result: "До обновления страницы отображается сумма со скидкой.",
            assign: "owner",
          },
        ],
      },
    ],
  },
  {
    key: "workspace",
    name: "Демо · Рабочее пространство",
    projects: [
      {
        key: "account",
        name: "Личный кабинет",
        description: "Профиль, настройки и история сеансов.",
        tickets: [
          {
            title: "Часовой пояс не сохраняется после повторного входа",
            priority: "MEDIUM",
            steps: ["Изменить часовой пояс в профиле.", "Выйти и войти снова."],
            expected_result: "В настройках выбран сохранённый часовой пояс.",
            actual_result: "В настройках снова отображается UTC.",
            start: true,
          },
          {
            title: "Длинное имя перекрывает кнопку выхода",
            priority: "LOW",
            steps: ["Указать длинное имя в профиле.", "Открыть меню аккаунта на телефоне."],
            expected_result: "Имя переносится, кнопка выхода целиком видна.",
            actual_result: "Имя выходит за границы меню и перекрывает кнопку.",
          },
        ],
      },
      {
        key: "reports",
        name: "Отчёты",
        description: "Отчёты по активности и выгрузка данных.",
        tickets: [
          {
            title: "В CSV не попадают записи за последний день периода",
            priority: "HIGH",
            steps: ["Выбрать период в отчёте.", "Скачать CSV.", "Проверить последний день периода."],
            expected_result: "В CSV есть все записи за выбранный период.",
            actual_result: "Записи за последний день пропущены.",
            assign: "developer",
          },
          {
            title: "При пустом отчёте доступна выгрузка без данных",
            priority: "LOW",
            steps: ["Выбрать период без записей.", "Нажать «Скачать CSV»."],
            expected_result: "Кнопка выгрузки недоступна.",
            actual_result: "Скачивается файл, содержащий только заголовки колонок.",
          },
        ],
      },
    ],
  },
];

const api = "http://localhost:3000/api/v1";

async function request(
  path,
  { body, method = body ? "POST" : "GET", token, key, allowUnauthorized = false } = {},
) {
  const headers = new Headers();
  const multipart = body instanceof FormData;
  if (body && !multipart) headers.set("Content-Type", "application/json");
  if (token) headers.set("Authorization", `Bearer ${token}`);
  if (key) {
    const idempotencyKey = createHash("sha256").update(`bugtracker-demo-v1:${key}`).digest("hex");
    headers.set("Idempotency-Key", idempotencyKey);
  }
  const response = await fetch(api + path, {
    method,
    headers,
    body: multipart ? body : body && JSON.stringify(body),
    signal: AbortSignal.timeout(15000),
  });
  if (allowUnauthorized && response.status === 401) return null;
  const data = await response.json();
  if (!response.ok) {
    const detail = Object.values(data.fields ?? {}).join(", ");
    throw new Error(`${path}: ${response.status} ${data.message ?? ""} ${detail}`.trim());
  }
  return data;
}

async function signIn({ name, email }) {
  const body = { email, password };
  return (
    (await request("/auth/login", { body, allowUnauthorized: true })) ??
    request("/auth/register", { body: { ...body, name } })
  );
}

async function seedAttachments(ticketPath, uploadPath, files, token, key) {
  const { items } = await request(`${ticketPath}/attachments?include_removed=true`, { token });
  const missing = files.filter(([name]) => !items.some((item) => item.file_name === name));
  if (!missing.length) return;

  const ticket = await request(ticketPath, { token });
  if (!ticket.available_actions.includes("edit")) {
    throw new Error(`Тикет «${ticket.title}» больше нельзя редактировать.`);
  }
  const attachmentIds = [...ticket.attachment_ids];
  if (attachmentIds.length + missing.length > 10) {
    throw new Error(`В тикете «${ticket.title}» недостаточно места для демофайлов.`);
  }
  for (const [name, content] of missing) {
    const body = new FormData();
    body.append("file", new Blob([content], { type: "text/plain" }), name);
    const { id } = await request(uploadPath, { body, token });
    attachmentIds.push(id);
  }
  await request(ticketPath, {
    method: "PUT",
    body: {
      expected_revision: ticket.revision,
      title: ticket.title,
      description: ticket.description,
      steps: ticket.steps,
      expected_result: ticket.expected_result,
      actual_result: ticket.actual_result,
      priority: ticket.priority,
      deadline: ticket.deadline,
      planning_reason: ticket.planning_reason,
      attachment_ids: attachmentIds,
    },
    token,
    key: `${key}:attachments:${attachmentIds.join(",")}`,
  });
}

const { access_token: ownerToken, user: owner } = await signIn(accounts.owner);
const { access_token: devToken, user: developer } = await signIn(accounts.developer);
await signIn(accounts.tester);
const assignees = { owner: owner.id, developer: developer.id };

for (const team of teams) {
  const { id } = await request("/teams", {
    body: { name: team.name, time_zone: "Asia/Tomsk" },
    token: ownerToken,
    key: team.key,
  });
  const path = `/teams/${id}`;
  const invites = [
    { email: accounts.developer.email, roles: ["DEVELOPER"] },
    { email: accounts.tester.email, roles: ["TESTER"] },
  ];
  if (guest && !Object.values(accounts).some(({ email }) => email === guest)) {
    invites.push({ email: guest, roles: ["TESTER", "DEVELOPER"] });
  }
  for (const { email, roles } of invites) {
    const { items, revision } = await request(`${path}/members`, { token: ownerToken });
    if (items.some((member) => member.email === email && member.active)) continue;
    await request(`${path}/members`, {
      body: { email, roles, expected_revision: revision },
      token: ownerToken,
      key: `${team.key}:member:${email}:${revision}`,
    });
  }

  for (const project of team.projects) {
    const projectKey = `${team.key}:${project.key}`;
    const { id: projectId } = await request(`${path}/projects`, {
      body: { name: project.name, description: project.description },
      token: ownerToken,
      key: projectKey,
    });
    for (const [index, { start, assign, files, ...ticket }] of project.tickets.entries()) {
      const ticketKey = `${projectKey}:ticket:${index + 1}`;
      const { id: ticketId, revision } = await request(`${path}/projects/${projectId}/tickets`, {
        body: {
          ...ticket,
          description: ticket.actual_result,
          assignee_id: assignees[start ? "developer" : assign] ?? null,
        },
        token: ownerToken,
        key: ticketKey,
      });
      if (start) {
        await request(`${path}/tickets/${ticketId}/start`, {
          body: { expected_revision: revision },
          token: devToken,
          key: `${ticketKey}:start`,
        });
      }
      if (files) {
        await seedAttachments(
          `${path}/tickets/${ticketId}`,
          `${path}/projects/${projectId}/uploads`,
          files,
          ownerToken,
          ticketKey,
        );
      }
    }
  }
  console.log(`${team.name} — http://localhost:3000/teams/${id}/tickets`);
}

console.log(`Демоаккаунты: ${Object.values(accounts).map(({ email }) => email).join(", ")}`);
