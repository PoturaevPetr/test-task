package repository

import (
	"context"
	"errors"
	"fmt"

	"hr-app/internal/models"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrDepartmentNotFound = errors.New("department not found")

type DepartmentRepository struct {
	pool *pgxpool.Pool
}

func NewDepartmentRepository(pool *pgxpool.Pool) *DepartmentRepository {
	return &DepartmentRepository{pool: pool}
}

func (r *DepartmentRepository) List(ctx context.Context) ([]models.Department, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, name FROM departments ORDER BY id
	`)
	if err != nil {
		return nil, fmt.Errorf("list departments: %w", err)
	}
	defer rows.Close()

	var departments []models.Department
	for rows.Next() {
		var dep models.Department
		if err := rows.Scan(&dep.ID, &dep.Name); err != nil {
			return nil, fmt.Errorf("scan department: %w", err)
		}
		departments = append(departments, dep)
	}

	if departments == nil {
		departments = []models.Department{}
	}

	return departments, rows.Err()
}

func (r *DepartmentRepository) GetByID(ctx context.Context, id int) (models.Department, error) {
	var dep models.Department
	err := r.pool.QueryRow(ctx, `SELECT id, name FROM departments WHERE id = $1`, id).
		Scan(&dep.ID, &dep.Name)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.Department{}, ErrDepartmentNotFound
		}
		return models.Department{}, fmt.Errorf("get department: %w", err)
	}

	rows, err := r.pool.Query(ctx, `
		SELECT e.id, e.name, e.position,
		       COALESCE(array_agg(d2.name ORDER BY d2.name) FILTER (WHERE d2.id IS NOT NULL), '{}'),
		       COALESCE(array_agg(d2.id ORDER BY d2.name) FILTER (WHERE d2.id IS NOT NULL), '{}')
		FROM employees e
		INNER JOIN employee_departments ed ON ed.employee_id = e.id
		LEFT JOIN employee_departments ed2 ON ed2.employee_id = e.id
		LEFT JOIN departments d2 ON d2.id = ed2.department_id
		WHERE ed.department_id = $1
		GROUP BY e.id, e.name, e.position
		ORDER BY e.id
	`, id)
	if err != nil {
		return models.Department{}, fmt.Errorf("get department employees: %w", err)
	}
	defer rows.Close()

	dep.Employees = []models.Employee{}
	for rows.Next() {
		emp, err := scanEmployee(rows)
		if err != nil {
			return models.Department{}, fmt.Errorf("scan department employee: %w", err)
		}
		dep.Employees = append(dep.Employees, emp)
	}

	return dep, rows.Err()
}

func (r *DepartmentRepository) Create(ctx context.Context, input models.DepartmentInput) (models.Department, error) {
	var dep models.Department
	err := r.pool.QueryRow(ctx, `
		INSERT INTO departments (name) VALUES ($1) RETURNING id, name
	`, input.Name).Scan(&dep.ID, &dep.Name)
	if err != nil {
		return models.Department{}, fmt.Errorf("create department: %w", err)
	}
	dep.Employees = []models.Employee{}
	return dep, nil
}

func (r *DepartmentRepository) Update(ctx context.Context, id int, input models.DepartmentInput) (models.Department, error) {
	var dep models.Department
	err := r.pool.QueryRow(ctx, `
		UPDATE departments SET name = $1 WHERE id = $2 RETURNING id, name
	`, input.Name, id).Scan(&dep.ID, &dep.Name)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.Department{}, ErrDepartmentNotFound
		}
		return models.Department{}, fmt.Errorf("update department: %w", err)
	}
	dep.Employees = []models.Employee{}
	return dep, nil
}

func (r *DepartmentRepository) Delete(ctx context.Context, id int) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM departments WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete department: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrDepartmentNotFound
	}
	return nil
}
