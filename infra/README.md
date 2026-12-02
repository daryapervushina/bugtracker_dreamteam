# BugTracker

## Сервисы

- `api/auth` — пользователи, пароли, токены и сессии.
- `api/tracker` — команды, права, проекты, баги, история и вложения.
- `api/notifications` — уведомления, прочтение и SSE.
- `web` — Next.js, CSS Modules и Bun.

Каждый Go-сервис имеет свой `go.mod`, точку входа в `cmd`, внутренние пакеты и Dockerfile. Контекст сборки образа — директория сервиса. Для одиночного образа используйте, например, `docker build -t bugtracker-auth ./api/auth`. Compose и Ansible передают YAML-конфигурации при запуске контейнера.

Сервисы имеют отдельные базы и роли в одном PostgreSQL. Чужие таблицы недоступны. Публичные маршруты `/api/v1` сохранены. Фронтенд проксирует их локально; на VPS маршрутизацией занимается Traefik.

JWT подписывает только auth. Tracker и notifications проверяют сессии через его внутренний HTTP API. Notifications проверяет членство в команде через tracker. Внутренние запросы защищены отдельными сервисными ключами.

Tracker сохраняет событие outbox в той же транзакции, что изменение бага и историю. Обработчик повторяет доставку до успешного ответа notifications. Inbox получателя устраняет дубли по паре события и пользователя. SSE восстанавливается по `Last-Event-ID` и повторно проверяет доступ, в том числе каждые 15 секунд при бездействии.

## Локальный запуск

Нужны Docker 28+ с Compose 2.32+ и Compose Watch, Go 1.27 и Bun 1.4.2.

При первом запуске создайте `infra/.env` по образцу `infra/.env.example` и заполните значения секретов. Обычные параметры лежат в `infra/configs/*.yaml`.

```sh
make -C infra run
```

Контейнеры работают в фоне. Приложение доступно на `http://localhost:3000`.

Для автоматического обновления при изменениях запустите Compose Watch.

```sh
(cd infra && docker compose -p bugtracker-services -f compose.yaml -f compose.dev.yaml watch --no-up)
```

Изменение Go-кода пересобирает соответствующий сервис, фронтенд обновляется через HMR. Ctrl+C завершает наблюдение за файлами. Команда `make -C infra down` останавливает и удаляет контейнеры, сохраняя данные.

Это новая установка с отдельными базами и volumes. Данные прежнего монолита не переносятся и автоматически не удаляются.

### Демоданные

После локального запуска можно заполнить очередь двумя демокомандами, четырьмя проектами и восемью тикетами. У тикетов разные приоритеты, есть задачи в очереди и в работе, с исполнителем и без него. К тикету о сортировке в «Каталоге товаров» прикреплены три текстовых файла, включая вымышленные данные для входа в тестовый каталог.

```sh
export DEMO_PASSWORD="$(openssl rand -hex 16)"
make -C infra seed-demo
```

Для входа используйте `anna@example.test` и значение `DEMO_PASSWORD`. Этим же паролем можно войти как разработчик (`ilya@example.test`) или тестировщик (`maria@example.test`). Для повторной загрузки используйте тот же пароль. Скрипт использует ключи идемпотентности, поэтому повторная загрузка не дублирует данные.

Если у вас уже есть локальный аккаунт, его можно добавить в обе демокоманды:

```sh
DEMO_MEMBER_EMAIL=you@example.test make -C infra seed-demo
```

## Подготовка VPS

Поддерживается один VPS: Ubuntu 24.04, amd64, публичный IPv4. Нужны SSH-доступ и пользователь с sudo. На VPS должен быть Python 3, а порты 80 и 443 должны пропускать входящие соединения. Docker устанавливается ролью Ansible.

На локальном компьютере нужны Docker с Buildx и Python 3.12 или новее. Образы собираются под `linux/amd64`, включая сборку с ARM-компьютера.

```sh
python3 -m venv infra/ansible/.venv
. infra/ansible/.venv/bin/activate
pip install -r infra/ansible/requirements.txt
(cd infra/ansible && ansible-galaxy collection install -r requirements.yaml -p .collections)
cp infra/ansible/inventory/hosts.example.yaml infra/ansible/inventory/hosts.yaml
cp infra/ansible/vault.example.yaml infra/ansible/inventory/group_vars/bugtracker/vault.yaml
```

В `hosts.yaml` укажите IP в `ansible_host` и `public_ipv4`, SSH-пользователя в `ansible_user`. По умолчанию используется SSH-agent; при необходимости добавьте `ansible_ssh_private_key_file`. Если sudo требует пароль, запускайте Ansible с `--ask-become-pass`.

Обычные настройки деплоя находятся в `inventory/group_vars/bugtracker/main.yaml`. Адрес по умолчанию — `https://bugs.<IP-с-дефисами>.nip.io`. Собственный DNS и регистрация домена не нужны. Для HTTP-01 Let’s Encrypt порт 80 должен быть доступен извне; сертификаты хранятся в постоянном volume Traefik.

Заполните `vault.yaml` разными случайными секретами длиной не менее 32 символов, без переводов строки. Например, каждое значение можно получить командой `openssl rand -hex 32`. Затем зашифруйте файл:

```sh
ansible-vault encrypt infra/ansible/inventory/group_vars/bugtracker/vault.yaml
```

Inventory, Vault, локальное окружение и архивы образов исключены из Git и Docker-контекстов сборки.

## Деплой

```sh
(cd infra/ansible && ansible-playbook -i inventory/hosts.yaml deploy.yaml --ask-vault-pass)
```

Ansible запросит пароль Vault. Для другого inventory передайте его путь через `-i`.

Роли выполняются в порядке `preflight`, `docker`, `artifacts`, `configuration`, `database`, `application`:

1. Проверяются ОС, архитектура, локальный Docker и разрешение nip.io.
2. Локально собираются приложения и загружаются образы PostgreSQL, S3, Traefik и Flyway нужной платформы.
3. Формируется tar-архив с manifest и SHA-256. Идентификатор релиза вычисляется из исходников, конфигурации и платформы.
4. Архив передаётся по SSH, проверяется и загружается в Docker. На VPS нет сборки и скачивания образов из registry.
5. При обновлении приложения останавливаются, создаётся SQL-копия PostgreSQL и запускаются миграции каждого сервиса.
6. Приложения запускаются, проверяются контейнеры, HTTPS, перенаправление с HTTP и публичные API. Только после проверок обновляется ссылка `current`.

На VPS релизы находятся в `/opt/bugtracker/releases`, секреты и резервные копии — в `/opt/bugtracker/shared`. У файлов секретов права `0600`; их значения не выводятся в Ansible. Базы, файлы и сертификаты сохраняются между релизами. Предыдущие релизы и образы автоматически не удаляются.

Допускается короткий перерыв при обновлении. Если миграция завершается ошибкой, приложения остаются остановленными до исправления; автоматического отката схемы нет. SQL-копия перед миграцией не заменяет резервную копию файлов S3.

nip.io предоставляет DNS, а сертификат выдаёт Let’s Encrypt: для первого успешного деплоя нужны доступность обоих сервисов и отсутствие ограничений выдачи сертификатов. На VPS также нужен интернет для установки системных пакетов и ACME.

## Проверки

```sh
go -C api/auth vet ./...
go -C api/tracker vet ./...
go -C api/notifications vet ./...
gofmt -l api/auth api/tracker api/notifications
(cd web && bun run typecheck && bun run lint)
(cd infra/ansible && ansible-playbook -i inventory/hosts.example.yaml deploy.yaml --syntax-check)
(cd infra/ansible && ansible-lint deploy.yaml)
```
