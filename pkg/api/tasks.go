package api

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/Aidajy111/go-final-project-main/pkg/db"
)

type TasksResp struct {
	Tasks []*db.Task `json:"tasks"`
}

func tasksHandler(w http.ResponseWriter, r *http.Request) {
	tasks, err := db.Tasks(50)
	if err != nil {
		writeError(w, err, http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, TasksResp{Tasks: tasks})
}

// POST /api/task/done?id=<id>
func taskDoneHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}

	idStr := r.URL.Query().Get("id")
	if idStr == "" {
		writeError(w, errors.New("id is required"), http.StatusBadRequest)
		return
	}
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		writeError(w, errors.New("invalid id"), http.StatusBadRequest)
		return
	}

	t, err := db.GetTask(id)
	if err != nil {
		writeError(w, err, http.StatusNotFound)
		return
	}

	// одноразовая → удалить
	if t.Repeat == "" {
		if err := db.DeleteTask(id); err != nil {
			writeError(w, err, http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{})
		return
	}

	// периодическая → вычислить следующую дату и обновить
	next, err := NextDate(time.Now(), t.Date, t.Repeat)
	if err != nil {
		writeError(w, err, http.StatusBadRequest)
		return
	}
	if err := db.UpdateDate(next, id); err != nil {
		writeError(w, err, http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{})
}

// DELETE /api/task?id=<id>
func taskDeleteHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	idStr := r.URL.Query().Get("id")
	if idStr == "" {
		writeError(w, errors.New("id is required"), http.StatusBadRequest)
		return
	}
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		writeError(w, errors.New("invalid id"), http.StatusBadRequest)
		return
	}

	if err := db.DeleteTask(id); err != nil {
		writeError(w, err, http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{})
}
