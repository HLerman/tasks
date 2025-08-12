package task

import (
	"io/ioutil"
	"os"
	"path/filepath"
)

type Task struct {
	Name    string
	Content string
}

func LoadTasks(tasksDir string) ([]Task, error) {
	files, err := ioutil.ReadDir(tasksDir)
	if err != nil {
		return nil, err
	}
	var tasks []Task
	for _, f := range files {
		if filepath.Ext(f.Name()) == ".md" {
			content, _ := os.ReadFile(filepath.Join(tasksDir, f.Name()))
			name := f.Name()[:len(f.Name())-3]
			tasks = append(tasks, Task{
				Name:    name,
				Content: string(content),
			})
		}
	}
	return tasks, nil
}

func SaveTask(tasksDir, name, content string) error {
	return os.WriteFile(filepath.Join(tasksDir, name+".md"), []byte(content), 0644)
}

func DeleteTask(tasksDir, name string) error {
	return os.Remove(filepath.Join(tasksDir, name+".md"))
}
