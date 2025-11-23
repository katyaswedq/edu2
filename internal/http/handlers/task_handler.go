package handlers

import (
	"EDU2/internal/domain"
	"EDU2/internal/service"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
)

type TaskHandler struct {
	service service.TaskService
}

func NewTaskHandler(s service.TaskService) *TaskHandler {
	return &TaskHandler{service: s}
}

func (h *TaskHandler) sendError(w http.ResponseWriter, code, message string, status int) {
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"code":    code,
		"message": message,
		"details": map[string]interface{}{},
	})
}

func (h *TaskHandler) sendMethodNotAllowed(w http.ResponseWriter) {
	h.sendError(w, "METHOD_NOT_ALLOWED", "Method not allowed", http.StatusMethodNotAllowed)
}

func (h *TaskHandler) sendValidationError(w http.ResponseWriter, message string) {
	h.sendError(w, "VALIDATION_FAILED", message, http.StatusBadRequest)
}

func (h *TaskHandler) sendNotFound(w http.ResponseWriter, message string) {
	h.sendError(w, "NOT_FOUND", message, http.StatusNotFound)
}

func (h *TaskHandler) sendInternalError(w http.ResponseWriter) {
	h.sendError(w, "INTERNAL_ERROR", "Internal server error", http.StatusInternalServerError)
}

func (h *TaskHandler) sendBadRequest(w http.ResponseWriter, message string) {
	h.sendError(w, "VALIDATION_FAILED", message, http.StatusBadRequest)
}

// CreateTask создает задачу в списке
// @Summary Создать задачу в списке
// @Description Создает новую задачу в указанном списке
// @Tags Tasks
// @Accept json
// @Produce json
// @Param listID path string true "UUID списка"
// @Param input body domain.CreateTaskRequest true "Данные задачи"
// @Success 201 {object} domain.Task
// @Failure 400 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/v1/lists/{listID}/tasks [post]
func (h *TaskHandler) CreateTask(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if r.Method != http.MethodPost {
		h.sendMethodNotAllowed(w)
		return
	}

	pathParts := strings.Split(r.URL.Path, "/")
	listID := pathParts[len(pathParts)-2]

	var input domain.CreateTaskRequest
	err := json.NewDecoder(r.Body).Decode(&input)
	if err != nil {
		h.sendBadRequest(w, "Invalid JSON format")
		return
	}

	task, err := h.service.CreateTask(r.Context(), listID, input.Text)
	if err != nil {
		if errors.Is(err, service.ErrTextRequired) {
			h.sendValidationError(w, err.Error())
			return
		}
		if errors.Is(err, service.ErrListNotFound) {
			h.sendNotFound(w, err.Error())
			return
		}
		h.sendInternalError(w)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(task)
}

// GetTaskByID возвращает задачу по ID
// @Summary Получить задачу по id
// @Description Возвращает задачу по идентификатору
// @Tags Tasks
// @Accept json
// @Produce json
// @Param taskID path string true "UUID задачи"
// @Success 200 {object} domain.Task
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/v1/tasks/{taskID} [get]
func (h *TaskHandler) GetTaskByID(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if r.Method != http.MethodGet {
		h.sendMethodNotAllowed(w)
		return
	}

	pathParts := strings.Split(r.URL.Path, "/")
	taskID := pathParts[len(pathParts)-1]

	task, err := h.service.GetTaskByID(r.Context(), taskID)
	if err != nil {
		if errors.Is(err, service.ErrTaskNotFound) {
			h.sendNotFound(w, err.Error())
			return
		}
		h.sendInternalError(w)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(task)
}

// GetTasksByListID возвращает задачи списка
// @Summary Получить задачи списка
// @Description Возвращает все задачи указанного списка с пагинацией
// @Tags Tasks
// @Accept json
// @Produce json
// @Param listID path string true "UUID списка"
// @Param limit query int false "Лимит" default(20)
// @Param offset query int false "Смещение" default(0)
// @Success 200 {array} domain.Task
// @Header 200 {string} X-Total-Count "Общее количество задач"
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/v1/lists/{listID}/tasks [get]
func (h *TaskHandler) GetTasksByListID(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if r.Method != http.MethodGet {
		h.sendMethodNotAllowed(w)
		return
	}

	pathParts := strings.Split(r.URL.Path, "/")
	listID := pathParts[len(pathParts)-2]

	limitStr := r.URL.Query().Get("limit")
	offsetStr := r.URL.Query().Get("offset")
	limit := 20
	offset := 0

	if limitStr != "" {
		limitInt, err := strconv.Atoi(limitStr)
		if err != nil || limitInt < 0 {
			h.sendValidationError(w, "limit must be a non-negative integer")
			return
		}
		limit = limitInt
	}

	if offsetStr != "" {
		offsetInt, err := strconv.Atoi(offsetStr)
		if err != nil || offsetInt < 0 {
			h.sendValidationError(w, "offset must be a non-negative integer")
			return
		}
		offset = offsetInt
	}

	tasks, total, err := h.service.GetTasksByListID(r.Context(), listID, limit, offset)
	if err != nil {
		if errors.Is(err, service.ErrListNotFound) {
			h.sendNotFound(w, err.Error())
			return
		}
		h.sendInternalError(w)
		return
	}

	w.Header().Set("X-Total-Count", strconv.Itoa(total))
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(tasks)
}

// UpdateTask обновляет задачу
// @Summary Обновить задачу
// @Description Обновляет текст и/или статус выполнения задачи
// @Tags Tasks
// @Accept json
// @Produce json
// @Param taskID path string true "UUID задачи"
// @Param input body domain.UpdateTaskRequest true "Данные для обновления"
// @Success 200 {object} domain.Task
// @Failure 400 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/v1/tasks/{taskID} [patch]
func (h *TaskHandler) UpdateTask(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if r.Method != http.MethodPatch {
		h.sendMethodNotAllowed(w)
		return
	}

	pathParts := strings.Split(r.URL.Path, "/")
	taskID := pathParts[len(pathParts)-1]

	var input domain.UpdateTaskRequest
	err := json.NewDecoder(r.Body).Decode(&input)
	if err != nil {
		h.sendBadRequest(w, "Invalid JSON format")
		return
	}

	task, err := h.service.UpdateTask(r.Context(), taskID, &input)
	if err != nil {
		if errors.Is(err, service.ErrTaskNotFound) {
			h.sendNotFound(w, err.Error())
			return
		}
		if errors.Is(err, service.ErrTextRequired) {
			h.sendValidationError(w, err.Error())
			return
		}
		h.sendInternalError(w)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(task)
}

// DeleteTask удаляет задачу
// @Summary Удалить задачу
// @Description Удаляет задачу по идентификатору
// @Tags Tasks
// @Accept json
// @Produce json
// @Param taskID path string true "UUID задачи"
// @Success 204
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/v1/tasks/{taskID} [delete]
func (h *TaskHandler) DeleteTask(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if r.Method != http.MethodDelete {
		h.sendMethodNotAllowed(w)
		return
	}

	pathParts := strings.Split(r.URL.Path, "/")
	taskID := pathParts[len(pathParts)-1]

	err := h.service.DeleteTask(r.Context(), taskID)
	if err != nil {
		if errors.Is(err, service.ErrTaskNotFound) {
			h.sendNotFound(w, err.Error())
			return
		}
		h.sendInternalError(w)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}