ALTER TABLE employees ADD COLUMN department_id INT REFERENCES departments(id) ON DELETE SET NULL;

UPDATE employees e
SET department_id = ed.department_id
FROM (
    SELECT DISTINCT ON (employee_id) employee_id, department_id
    FROM employee_departments
    ORDER BY employee_id, department_id
) ed
WHERE e.id = ed.employee_id;

DROP TABLE employee_departments;
