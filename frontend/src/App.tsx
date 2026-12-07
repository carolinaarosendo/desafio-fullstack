import { Column } from './components/Column'
import { TaskForm } from './components/TaskForm'
import { useTasks } from './hooks/useTasks'
import { COLUMNS, type TaskStatus } from './types/task'

function App() {
  const { tasks, loading, error, clearError, reload, createTask, updateTask, moveTask, deleteTask } = useTasks()

  const handleDropTask = (taskId: string, status: TaskStatus) => {
    const task = tasks.find((t) => t.id === taskId)
    if (task) moveTask(task, status)
  }

  return (
    <div className="app">
      <header className="app__header">
        <h1>Mini Kanban</h1>
        <p>Arraste os cards entre as colunas ou use as setas.</p>
      </header>

      <TaskForm onSubmit={createTask} />

      {error && (
        <div className="alert" role="alert">
          <span>{error}</span>
          <div>
            <button className="btn-link" onClick={reload}>
              Tentar novamente
            </button>
            <button className="btn-link" onClick={clearError} aria-label="Fechar aviso">
              ✕
            </button>
          </div>
        </div>
      )}

      {loading ? (
        <p className="loading">Carregando tarefas...</p>
      ) : (
        <main className="board">
          {COLUMNS.map((col) => (
            <Column
              key={col.status}
              status={col.status}
              title={col.title}
              tasks={tasks.filter((t) => t.status === col.status)}
              onUpdate={updateTask}
              onMove={moveTask}
              onDelete={deleteTask}
              onDropTask={handleDropTask}
            />
          ))}
        </main>
      )}
    </div>
  )
}

export default App