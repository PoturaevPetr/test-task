import { api } from './client'
import type { Employee, EmployeeInput } from '../types'

export function fetchEmployees(): Promise<Employee[]> {
  return api.get<Employee[]>('/employees') as Promise<Employee[]>
}

export function fetchEmployee(id: number): Promise<Employee> {
  return api.get<Employee>(`/employees/${id}`) as Promise<Employee>
}

export function createEmployee(data: EmployeeInput): Promise<Employee> {
  return api.post<Employee>('/employees', data) as Promise<Employee>
}

export function updateEmployee(id: number, data: EmployeeInput): Promise<Employee> {
  return api.put<Employee>(`/employees/${id}`, data) as Promise<Employee>
}

export function deleteEmployee(id: number): Promise<null> {
  return api.delete(`/employees/${id}`)
}
