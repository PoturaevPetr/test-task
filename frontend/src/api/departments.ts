import { api } from './client'
import type { Department, DepartmentInput } from '../types'

export function fetchDepartments(): Promise<Department[]> {
  return api.get<Department[]>('/departments') as Promise<Department[]>
}

export function fetchDepartment(id: number): Promise<Department> {
  return api.get<Department>(`/departments/${id}`) as Promise<Department>
}

export function createDepartment(data: DepartmentInput): Promise<Department> {
  return api.post<Department>('/departments', data) as Promise<Department>
}

export function updateDepartment(id: number, data: DepartmentInput): Promise<Department> {
  return api.put<Department>(`/departments/${id}`, data) as Promise<Department>
}

export function deleteDepartment(id: number): Promise<null> {
  return api.delete(`/departments/${id}`)
}
