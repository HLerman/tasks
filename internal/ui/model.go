package ui

import (
	"fmt"
	"os"
	"os/exec"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/glamour"

	"github.com/HLerman/tasks/internal/config"
	"github.com/HLerman/tasks/internal/task"
)

type Model struct {
	tasksDir string
	cfg      *config.Config
	tasks    []task.Task
	cursor   int
	viewMode bool
	viewText string
}

func NewModel(tasksDir string, cfg *config.Config) Model {
	tasks, _ := task.LoadTasks(tasksDir)
	return Model{tasksDir: tasksDir, cfg: cfg, tasks: tasks}
}

func (m Model) Init() tea.Cmd { return nil }

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q":
			return m, tea.Quit
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.cursor < len(m.tasks)-1 {
				m.cursor++
			}
		case "a":
			fmt.Print("Titre: ")
			var title string
			fmt.Scanln(&title)
			name := task.NormalizeName(title)
			m.cfg.Tasks[name] = config.TaskStatus{Done: false}
			editor := m.cfg.Editor
			cmd := exec.Command(editor, m.tasksDir+"/"+name+".md")
			cmd.Stdin = os.Stdin
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr
			_ = cmd.Run()
			m.tasks, _ = task.LoadTasks(m.tasksDir)
		case "e":
			if len(m.tasks) > 0 {
				editor := m.cfg.Editor
				name := m.tasks[m.cursor].Name
				cmd := exec.Command(editor, m.tasksDir+"/"+name+".md")
				cmd.Stdin = os.Stdin
				cmd.Stdout = os.Stdout
				cmd.Stderr = os.Stderr
				_ = cmd.Run()
				m.tasks, _ = task.LoadTasks(m.tasksDir)
			}
		case "v":
			if !m.viewMode && len(m.tasks) > 0 {
				renderer, _ := glamour.NewTermRenderer(
					glamour.WithAutoStyle(),
					glamour.WithWordWrap(80),
				)
				rendered, err := renderer.Render(m.tasks[m.cursor].Content)
				if err != nil {
					m.viewText = m.tasks[m.cursor].Content
				} else {
					m.viewText = rendered
				}
				m.viewMode = true
			} else {
				m.viewMode = false
			}
		case "d":
			if len(m.tasks) > 0 {
				name := m.tasks[m.cursor].Name
				st := m.cfg.Tasks[name]
				st.Done = !st.Done
				m.cfg.Tasks[name] = st
			}
		case "x":
			if len(m.tasks) > 0 {
				name := m.tasks[m.cursor].Name
				_ = task.DeleteTask(m.tasksDir, name)
				delete(m.cfg.Tasks, name)
				m.tasks, _ = task.LoadTasks(m.tasksDir)
				if m.cursor >= len(m.tasks) && m.cursor > 0 {
					m.cursor--
				}
			}
		}
	}
	return m, nil
}

func (m Model) View() string {
	if m.viewMode {
		return m.viewText + "\n\n[Press v to return]"
	}
	s := "Tâches:\n\n"
	for i, t := range m.tasks {
		cursor := " "
		if m.cursor == i {
			cursor = ">"
		}
		status := "[ ]"
		if m.cfg.Tasks[t.Name].Done {
			status = "[x]"
		}
		s += fmt.Sprintf("%s %s %s\n", cursor, status, t.Name)
	}
	s += "\n↑/↓ : Naviguer | a : Ajouter | e : Éditer | v : Voir | d : Done | x : Supprimer | q : Quitter"
	return s
}
