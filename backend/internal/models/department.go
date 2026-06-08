package models

type Department struct {
	ID        int        `json:"id"`
	Name      string     `json:"name"`
	Employees []Employee `json:"employees,omitempty"`
}

type DepartmentInput struct {
	Name string `json:"name" binding:"required,min=2,max=255"`
}
