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

type ListHandler struct {
	service service.ListService
}

func NewListHandler(s service.ListService) *ListHandler {
	return &ListHandler{service: s}
}

func (h *ListHandler) sendError(w http.ResponseWriter, code, message string, status int) {
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"code":    code,
		"message": message,
		"details": map[string]interface{}{},
	})
}

func (h *ListHandler) sendMethodNotAllowed(w http.ResponseWriter) {
	h.sendError(w, "METHOD_NOT_ALLOWED", "Method not allowed", http.StatusMethodNotAllowed)
}

func (h *ListHandler) sendValidationError(w http.ResponseWriter, message string) {
	h.sendError(w, "VALIDATION_FAILED", message, http.StatusBadRequest)
}

func (h *ListHandler) sendNotFound(w http.ResponseWriter, message string) {
	h.sendError(w, "NOT_FOUND", message, http.StatusNotFound)
}

func (h *ListHandler) sendInternalError(w http.ResponseWriter) {
	h.sendError(w, "INTERNAL_ERROR", "Internal server error", http.StatusInternalServerError)
}

func (h *ListHandler) sendBadRequest(w http.ResponseWriter, message string) {
	h.sendError(w, "VALIDATION_FAILED", message, http.StatusBadRequest)
}

// CreateList создает список
// @Summary Создать список
// @Description Создает новый список
// @Tags Lists
// @Accept json
// @Produce json
// @Param input body domain.CreateListRequest true "Данные списка"
// @Success 201 {object} domain.List
// @Failure 400 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/v1/lists [post]
func (h *ListHandler) CreateList(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if r.Method != http.MethodPost {
		h.sendMethodNotAllowed(w)
		return
	}
	var input domain.CreateListRequest
	err := json.NewDecoder(r.Body).Decode(&input)
	if err != nil {
		h.sendBadRequest(w, "Invalid JSON format")
		return
	}
	
	list, err := h.service.CreateList(r.Context(), input.Title, input.Description)
	if err != nil {
		if errors.Is(err, service.ErrTitleRequired) {
			h.sendValidationError(w, err.Error())
			return
		}
		h.sendInternalError(w)
		return
	} else {
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(list)
	}
}

// GetListByID возвращает список по ID
// @Summary Получить список по id
// @Description Возвращает список по идентификатору
// @Tags Lists
// @Accept json
// @Produce json
// @Param id path string true "UUID списка"
// @Success 200 {object} domain.List
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/v1/lists/{id} [get]
func (h *ListHandler) GetListByID(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if r.Method != http.MethodGet {
		h.sendMethodNotAllowed(w)
		return
	}
	pathPart := strings.Split(r.URL.Path, "/")
	id := pathPart[len(pathPart)-1]
	list, err := h.service.GetListByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, service.ErrListNotFound) {
			h.sendNotFound(w, err.Error())
			return
		}
		h.sendInternalError(w)
		return
	} else {
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(list)
	}
}

// GetAllLists возвращает все списки
// @Summary Получить списки
// @Description Возвращает все списки с пагинацией
// @Tags Lists
// @Accept json
// @Produce json
// @Param limit query int false "Лимит" default(20)
// @Param offset query int false "Смещение" default(0)
// @Success 200 {array} domain.List
// @Header 200 {string} X-Total-Count "Общее количество списков"
// @Failure 500 {object} map[string]interface{}
// @Router /api/v1/lists [get]
func (h *ListHandler) GetAllLists(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if r.Method != http.MethodGet {
		h.sendMethodNotAllowed(w)
		return
	}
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
	lists, total, err := h.service.GetAllLists(r.Context(), limit, offset)
	if err != nil {
		h.sendInternalError(w)
		return
	}
	w.Header().Set("X-Total-Count", strconv.Itoa(total))
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(lists)
}

func (h *ListHandler) SearchLists(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if r.Method != http.MethodGet {
		h.sendMethodNotAllowed(w)
		return
	}
	
	query := r.URL.Query().Get("q")
	if query == "" {
		h.sendValidationError(w, "search query (q) parameter is required")
		return
	}
	
	lists, err := h.service.SearchListsByTitle(r.Context(), query)
	if err != nil {
		h.sendInternalError(w)
		return
	}
	
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(lists)
}

// UpdateList обновляет список
// @Summary Обновить список
// @Description Обновляет заголовок списка
// @Tags Lists
// @Accept json
// @Produce json
// @Param id path string true "UUID списка"
// @Param input body domain.UpdateListRequest true "Данные для обновления"
// @Success 200 {object} domain.List
// @Failure 400 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/v1/lists/{id} [patch]
func (h *ListHandler) UpdateList(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if r.Method != http.MethodPatch {
		h.sendMethodNotAllowed(w)
		return
	}
	pathParts := strings.Split(r.URL.Path, "/")
	id := pathParts[len(pathParts)-1]
	var input domain.UpdateListRequest
	err := json.NewDecoder(r.Body).Decode(&input)
	if err != nil {
		h.sendBadRequest(w, "Invalid JSON format")
		return
	}
	
	list, err := h.service.UpdateList(r.Context(), id, input.Title, input.Description)
	if err != nil {
		if errors.Is(err, service.ErrListNotFound) {
			h.sendNotFound(w, err.Error())
			return
		}
		if errors.Is(err, service.ErrTitleRequired) {
			h.sendValidationError(w, err.Error())
			return
		}
		h.sendInternalError(w)
		return
	}
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(list)
}

// DeleteList удаляет список
// @Summary Удалить список
// @Description Удаляет список по идентификатору
// @Tags Lists
// @Accept json
// @Produce json
// @Param id path string true "UUID списка"
// @Success 204
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/v1/lists/{id} [delete]
func (h *ListHandler) DeleteList(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if r.Method != http.MethodDelete {
		h.sendMethodNotAllowed(w)
		return
	}
	pathParts := strings.Split(r.URL.Path, "/")
	id := pathParts[len(pathParts)-1]
	err := h.service.DeleteList(r.Context(), id)
	if err != nil {
		if errors.Is(err, service.ErrListNotFound) {
			h.sendNotFound(w, err.Error())
			return
		}
		h.sendInternalError(w)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// SearchLists ищет списки по заголовку
// @Summary Поиск списков
// @Description Ищет списки по заголовку
// @Tags Lists
// @Accept json
// @Produce json
// @Param q query string true "Поисковый запрос"
// @Success 200 {array} domain.List
// @Failure 400 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/v1/lists/search [get]
func (h *ListHandler) HealthCheck(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if r.Method != http.MethodGet {
		h.sendMethodNotAllowed(w)
		return
	}
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status": "ok",
	})
}