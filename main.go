package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	tasklogic "tasktracker/task_logic"
)

func main() {
	a := tasklogic.NewTaskStorage()
	scanner := bufio.NewScanner(os.Stdin)
	file, err := os.OpenFile("log.txt", os.O_CREATE|os.O_APPEND|os.O_TRUNC, 0666)
	if err != nil {
		fmt.Println("Ошибка открытия лог")
	}
	fmt.Println("Task Tracker. Доступные команды:")
	fmt.Println("  add [status]  <description>          - добавить задачу (статус по умолчанию: todo)")
	fmt.Println("  update <id> <description>           - обновить описание задачи")
	fmt.Println("  delete <id>                         - удалить задачу")
	fmt.Println("  mark-in-progres <id>                - перевести задачу в статус in-progress")
	fmt.Println("  mark-done <id>                      - перевести задачу в статус done")
	fmt.Println("  list [status]                       - показать все задачи или отфильтровать по статусу")
	fmt.Println("  exit                                - выйти из программы")
	fmt.Println()

	for {
		fmt.Print("> ")
		if !scanner.Scan() {
			break
		}
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		buf := []byte(line)
		_, err := file.Write(buf)
		file.WriteString("\n")
		if err != nil {
			fmt.Println("Ошибка записи в лог")
		}
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		cmd := fields[0]
		switch cmd {
		case "add":
			if len(fields) < 2 {
				fmt.Println("Некоректные аргументы")
				continue
			}
			desc := ""
			for i := 2; i < len(fields); i++ {
				desc += fields[i]
				desc += " "
			}
			stat := "todo"
			if len(fields) >= 3 {
				stat = fields[1]
			}
			id, err := a.NewTask(desc, stat)
			if err != nil {
				fmt.Printf("Ошибка при добавлении задачи: %v\n", err)
			} else {
				fmt.Printf("Задача добавлена с ID: %d\n", id)
			}
		case "update":
			if len(fields) < 3 {
				fmt.Println("Некоректные аргументы")
				continue
			}
			id, err := strconv.Atoi(fields[1])
			if err != nil {
				fmt.Printf("Ошибка: ID должен быть числом (%v)\n", err)
				continue
			}
			desc := ""
			for i := 2; i < len(fields); i++ {
				desc += fields[i]
				desc += " "
			}
			err = a.UpdateTask(id, desc)
			if err != nil {
				fmt.Printf("Ошибка обновления: %v\n", err)
			} else {
				fmt.Printf("Задача %d обновлена\n", id)
			}
		case "delete":
			if len(fields) < 2 {
				fmt.Println("Ошибка: укажите ID задачи")
				continue
			}
			id, err := strconv.Atoi(fields[1])
			if err != nil {
				fmt.Printf("Ошибка: ID должен быть числом (%v)\n", err)
				continue
			}
			err = a.DeleteTask(id)
			if err != nil {
				fmt.Printf("Ошибка удаления: %v\n", err)
			} else {
				fmt.Printf("Задача %d удалена\n", id)
			}
		case "mark-in-progres":
			if len(fields) < 2 {
				fmt.Println("Ошибка: укажите ID задачи")
				continue
			}
			id, err := strconv.Atoi(fields[1])
			if err != nil {
				fmt.Printf("Ошибка: ID должен быть числом (%v)\n", err)
				continue
			}
			err = a.UpdateStatus(id, "in-progress")
			if err != nil {
				fmt.Printf("Ошибка обновления статуса: %v\n", err)
			} else {
				fmt.Printf("Задача %d переведена в статус 'in-progress'\n", id)
			}
		case "mark-done":
			if len(fields) < 2 {
				fmt.Println("Ошибка: укажите ID задачи")
				continue
			}
			id, err := strconv.Atoi(fields[1])
			if err != nil {
				fmt.Printf("Ошибка: ID должен быть числом (%v)\n", err)
				continue
			}
			err = a.UpdateStatus(id, "done")
			if err != nil {
				fmt.Printf("Ошибка обновления статуса: %v\n", err)
			} else {
				fmt.Printf("Задача %d переведена в статус 'done'\n", id)
			}
		case "list":
			status := ""
			if len(fields) >= 2 {
				status = fields[1]
			}
			output, err := a.FormatTasks(status)
			if err != nil {
				fmt.Printf("Ошибка: %v\n", err)
			} else {
				fmt.Print(output)
			}
		case "exit":
			fmt.Println("Выход из программы.")
			return
		default:
			fmt.Printf("Неизвестная команда: %s\n", cmd)
			fmt.Println("Доступные команды: add, update, delete, mark-in-progres, mark-done, list, exit")
		}
	}
}
