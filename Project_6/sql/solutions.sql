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


