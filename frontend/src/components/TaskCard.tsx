import { useState, type FormEvent } from 'react'
import { COLUMNS, type Task, type TaskInput, type TaskStatus } from '../types/task'

interface TaskCardProps {
  task: Task
  onUpdate: (task: Task, changes: Partial<TaskInput>) => Promise<boolean>
  onMove: (task: Task, status: TaskStatus) => void
  onDelete: (id: string) => Promise<boolean>
}

export function TaskCard({ task, onUpdate, onMove, onDelete }: TaskCardProps) {
  const [editing, setEditing] = useState(false)
  const [title, setTitle] = useState(task.title)
  const [description, setDescription] = useState(task.description ?? '')
  const [busy, setBusy] = useState(false)

  const index = COLUMNS.findIndex((c) => c.status === task.status)
  const prev = COLUMNS[index - 1]
  const next = COLUMNS[index + 1]

  const startEdit = () => {
    setTitle(task.title)
    setDescription(task.description ?? '')
    setEditing(true)
  }

  const handleSave = async (e: FormEvent) => {
    e.preventDefault()
    if (!title.trim()) return
    setBusy(true)
    const ok = await onUpdate(task, { title, description })
    setBusy(false)
    if (ok) setEditing(false)
  }

  const handleDelete = async () => {
    if (!window.confirm(`Excluir a tarefa "${task.title}"?`)) return
    setBusy(true)
    const ok = await onDelete(task.id)
    if (!ok) setBusy(false)
  }

  if (editing) {
    return (
      <form className="card card--editing" onSubmit={handleSave}>
        <input value={title} onChange={(e) => setTitle(e.target.value)} maxLength={120} autoFocus required />
        <textarea
          value={description}
          onChange={(e) => setDescription(e.target.value)}
          placeholder="Descrição (opcional)"
          maxLength={500}
          rows={3}
        />
        <div className="card__actions">
          <button type="submit" disabled={busy || !title.trim()}>
            {busy ? 'Salvando...' : 'Salvar'}
          </button>
          <button type="button" className="btn-secondary" onClick={() => setEditing(false)} disabled={busy}>
            Cancelar
          </button>
        </div>
      </form>
    )
  }

  return (
    <article
      className={`card ${busy ? 'card--busy' : ''}`}
      draggable={!busy}
      onDragStart={(e) => e.dataTransfer.setData('text/plain', task.id)}
    >
      <h3>{task.title}</h3>
      {task.description && <p>{task.description}</p>}

      <div className="card__actions">
        {prev && (
          <button className="btn-icon" title={`Mover para ${prev.title}`} onClick={() => onMove(task, prev.status)}>
            ←
          </button>
        )}
        {next && (
          <button className="btn-icon" title={`Mover para ${next.title}`} onClick={() => onMove(task, next.status)}>
            →
          </button>
        )}
        <span className="card__spacer" />
        <button className="btn-link" onClick={startEdit} disabled={busy}>
          Editar
        </button>
        <button className="btn-link btn-danger" onClick={handleDelete} disabled={busy}>
          Excluir
        </button>
      </div>
    </article>
  )
}