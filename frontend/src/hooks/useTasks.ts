import { useCallback, useEffect, useState } from 'react'
import { tasksApi } from '../api/tasks'
import type { Task, TaskInput, TaskStatus } from '../types/task'

// useTasks guarda a lista de tarefas e expõe as ações do Kanban.
export function useTasks() {
  const [tasks, setTasks] = useState<Task[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)

  // Busca a lista na API. Usado na carga inicial e no botão "Tentar novamente".
  const fetchTasks = useCallback(() => {
    tasksApi
      .list()
      .then((data) => {
        setTasks(data)
        setError(null)
      })
      .catch((err: Error) => setError(err.message))
      .finally(() => setLoading(false))
  }, [])

  useEffect(fetchTasks, [fetchTasks])

  const reload = () => {
    setLoading(true)
    fetchTasks()
  }

  // run executa uma ação e mostra o erro, se houver. Retorna true se deu certo.
  const run = async (action: () => Promise<void>) => {
    setError(null)
    try {
      await action()
      return true
    } catch (err) {
      setError((err as Error).message)
      return false
    }
  }

  const createTask = (input: TaskInput) =>
    run(async () => {
      const task = await tasksApi.create(input)
      setTasks((prev) => [...prev, task])
    })

  const updateTask = (task: Task, changes: Partial<TaskInput>) =>
    run(async () => {
      const updated = await tasksApi.update(task.id, {
        title: changes.title ?? task.title,
        description: changes.description ?? task.description,
        status: changes.status ?? task.status,
      })
      setTasks((prev) => prev.map((t) => (t.id === task.id ? updated : t)))
    })

  // moveTask atualiza a tela na hora e desfaz a mudança se a API falhar.
  const moveTask = async (task: Task, status: TaskStatus) => {
    if (task.status === status) return
    const previous = tasks
    setTasks((prev) => prev.map((t) => (t.id === task.id ? { ...t, status } : t)))
    const ok = await updateTask(task, { status })
    if (!ok) setTasks(previous)
  }

  const deleteTask = (id: string) =>
    run(async () => {
      await tasksApi.remove(id)
      setTasks((prev) => prev.filter((t) => t.id !== id))
    })

  return { tasks, loading, error, clearError: () => setError(null), reload, createTask, updateTask, moveTask, deleteTask }
}