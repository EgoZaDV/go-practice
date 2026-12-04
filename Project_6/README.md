# Практическая работа № 6. PostgreSQL, SQL и связанные таблицы

## Содержание

- [Проверки](#таблица-проверок)
- [Код программы](#код-файла-с-задачами-для-самостоятельного-решения)
- [Пояснения для задач](#пояснения)
- [Запуск файла](#запуск-файла)
- [Дополнительное задание](#решение-дополнительного-задания-в-интерактивной-консоли-psql)
- [Итог](#итог)

## Таблица проверок

| Действие | Результат |
| --- | --- |
| Посмотреть таблицы через \dt | Вывелась таблица, ```projects``` ; ```tasks``` |
| ```SELECT COUNT(*) FROM projects``` после seed | ```2``` |
| ```SELECT COUNT(*) FROM tasks``` после seed | ```4``` |
| Выбрать новые задачи с приоритетом ≥ 2 | Написать API (3) ; Изучить Go (2) |
| Объединить tasks и projects | У каждой задачи корректное название проекта |
| Выполнить ```04_mutations.sql``` | 2 проекта и 4 задачи, нет «Временной задачи» |
| ```05_verify.sql``` | Сообщение ```NOTICE: OK``` |
| Вставить задачу с ```project_id=999999``` | Ошибка внешнего ключа, строка не создана |
| Вставить приоритет 9 | Ошибка ```CHECK```, строка не создана |
| Удалить проект с задачами | Ошибка ```RESTRICT```, данные на месте |

## Код файла с задачами для самостоятельного решения

```sql
-- 1 Задание
SELECT t.id, t.title, t.status, t.priority
FROM tasks AS t
JOIN projects AS p ON p.id = t.project_id
WHERE p.name = 'Учебный бэкенд'
    AND status = 'new'
ORDER BY t.priority DESC, t.id ASC;

-- 2 Задание
SELECT p.name AS project_name, COUNT(t.id) AS tasks_count
FROM projects AS p
LEFT JOIN tasks AS t ON t.project_id = p.id
GROUP BY p.id, p.name
ORDER BY p.name;

-- 3 задание
INSERT INTO projects (name) VALUES ('Аналитика');

-- 4 задание
UPDATE tasks
SET status = 'done'
WHERE id = 1
RETURNING id, title, status;
```

## Пояснения

### Для задания 2

LEFT JOIN берет все записи из левой таблицы ```projects``` и присоединяет подходящие строки из правой ```tasks```, если у проекта нет задач, то строка проекта все равно попадает в результат, а поля таблицы ```tasks``` заполняются ```NULL```

### Для задания 4

В ```01_schema.sql``` на названия не наложены ограничения ```UNIQUE```, из-за чего у задач могут дублироваться названия. Столбец ```id``` является первичным ключом, поэтому он уникален.

## Запуск файла

```
id |      title       | status | priority 
----+------------------+--------+----------
  2 | Написать API     | new    |        3
  3 | Изучить Go       | new    |        2
  1 | Временная задача | new    |        1
(3 rows)

   project_name   | tasks_count 
------------------+-------------
 Мобильный клиент |           1
 Учебный бэкенд   |           3
(2 rows)

INSERT 0 1
 id |      title       | status 
----+------------------+--------
  1 | Временная задача | done
(1 row)

UPDATE 1
```

## Решение дополнительного задания в интерактивной консоли psql

```
tasks_lab=# SELECT COUNT(*) FROM tasks;
 count 
-------
     4
(1 row)

tasks_lab=# BEGIN;
BEGIN
tasks_lab=*# INSERT INTO tasks (project_id, title, priority)
tasks_lab-*# VALUES (1, 'Тестовая задача для отката', 1);
INSERT 0 1
tasks_lab=*# SELECT COUNT(*) FROM tasks;
 count 
-------
     5
(1 row)

tasks_lab=*# ROLLBACK;
ROLLBACK
tasks_lab=# SELECT COUNT(*) FROM tasks;
 count 
-------
     4
(1 row)

tasks_lab=# \q
```

## Итог

Выполнил все задания и все проверки, эта практика очень понравилась