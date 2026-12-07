import { useState, type FormEvent } from 'react'
import type { TaskInput } from '../types/task'

interface TaskFormProps {
  onSubmit: (input: TaskInput) => Promise<boolean>
}

export function TaskForm({ onSubmit }: TaskFormProps) {
  const [title, setTitle] = useState('')
  const [description, setDescription] = useState('')
  const [saving, setSaving] = useState(false)

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault()
    if (!title.trim()) return

    setSaving(true)
    const ok = await onSubmit({ title, description })
    setSaving(false)

    if (ok) {
      setTitle('')
      setDescription('')
    }
  }

  return (
    <form className="task-form" onSubmit={handleSubmit}>
      <input
        placeholder="Título da tarefa *"
        value={title}
        onChange={(e) => setTitle(e.target.value)}
        maxLength={120}
        required
      />
      <input
        placeholder="Descrição (opcional)"
        value={description}
        onChange={(e) => setDescription(e.target.value)}
        maxLength={500}
      />
      <button type="submit" disabled={saving || !title.trim()}>
        {saving ? 'Adicionando...' : 'Adicionar'}
      </button>
    </form>
  )
}