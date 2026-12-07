import { useState, type DragEvent } from 'react'
import type { Task, TaskInput, TaskStatus } from '../types/task'
import { TaskCard } from './TaskCard'

interface ColumnProps {
  status: TaskStatus
  title: string
  tasks: Task[]
  onUpdate: (task: Task, changes: Partial<TaskInput>) => Promise<boolean>
  onMove: (task: Task, status: TaskStatus) => void
  onDelete: (id: string) => Promise<boolean>
  onDropTask: (taskId: string, status: TaskStatus) => void
}

export function Column({ status, title, tasks, onUpdate, onMove, onDelete, onDropTask }: ColumnProps) {
  const [isOver, setIsOver] = useState(false)

  const handleDrop = (e: DragEvent) => {
    e.preventDefault()
    setIsOver(false)
    const taskId = e.dataTransfer.getData('text/plain')
    if (taskId) onDropTask(taskId, status)
  }

  return (
    <section
      className={`column column--${status} ${isOver ? 'column--over' : ''}`}
      aria-label={title}
      onDragOver={(e) => {
        e.preventDefault()
        setIsOver(true)
      }}
      onDragLeave={() => setIsOver(false)}
      onDrop={handleDrop}
    >
      <header className="column__header">
        <h2>{title}</h2>
        <span className="column__count">{tasks.length}</span>
      </header>

      <div className="column__body">
        {tasks.length === 0 ? (
          <p className="column__empty">Nenhuma tarefa aqui.</p>
        ) : (
          tasks.map((task) => (
            <TaskCard key={task.id} task={task} onUpdate={onUpdate} onMove={onMove} onDelete={onDelete} />
          ))
        )}
      </div>
    </section>
  )
}