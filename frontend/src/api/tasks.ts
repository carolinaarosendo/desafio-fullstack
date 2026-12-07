import type { Task, TaskInput } from '../types/task'

const API_URL = import.meta.env.VITE_API_URL ?? 'http://localhost:8080'

// request centraliza as chamadas à API e transforma erros HTTP em exceções
// com a mensagem enviada pelo backend.
async function request<T>(path: string, options: RequestInit = {}): Promise<T> {
  let response: Response
  try {
    response = await fetch(`${API_URL}${path}`, {
      headers: { 'Content-Type': 'application/json' },
      ...options,
    })
  } catch {
    throw new Error('Não foi possível conectar à API. Verifique se o backend está rodando.')
  }

  if (!response.ok) {
    const body = await response.json().catch(() => null)
    throw new Error(body?.error ?? `Erro ${response.status}`)
  }

  if (response.status === 204) return undefined as T
  return response.json()
}

export const tasksApi = {
  list: () => request<Task[]>('/tasks'),
  create: (input: TaskInput) =>
    request<Task>('/tasks', { method: 'POST', body: JSON.stringify(input) }),
  update: (id: string, input: TaskInput) =>
    request<Task>(`/tasks/${id}`, { method: 'PUT', body: JSON.stringify(input) }),
  remove: (id: string) => request<void>(`/tasks/${id}`, { method: 'DELETE' }),
}