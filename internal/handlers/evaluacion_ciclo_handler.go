package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"atletismo-api/internal/models"
)

// ListarEvaluaciones atiende GET /api/v1/evaluaciones
func (s *Server) ListarEvaluaciones(w http.ResponseWriter, r *http.Request) {
	evaluaciones := s.Storage.ListarEvaluaciones()
	ResponderJSON(w, http.StatusOK, evaluaciones)
}

// ObtenerEvaluacion atiende GET /api/v1/evaluaciones/{id}
func (s *Server) ObtenerEvaluacion(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil || id <= 0 {
		ResponderError(w, http.StatusBadRequest, "id debe ser un numero entero positivo")
		return
	}
	eval, encontrado := s.Storage.BuscarEvaluacionPorID(id)
	if !encontrado {
		ResponderError(w, http.StatusNotFound, "evaluacion no encontrada")
		return
	}
	ResponderJSON(w, http.StatusOK, eval)
}

// CrearEvaluacion atiende POST /api/v1/evaluaciones
func (s *Server) CrearEvaluacion(w http.ResponseWriter, r *http.Request) {
	var nueva models.EvaluacionCiclo
	if err := json.NewDecoder(r.Body).Decode(&nueva); err != nil {
		ResponderError(w, http.StatusBadRequest, "JSON invalido: "+err.Error())
		return
	}
	if nueva.CicloEntrenamientoID <= 0 {
		ResponderError(w, http.StatusBadRequest, "el campo ciclo_entrenamiento_id es obligatorio")
		return
	}
	if nueva.NivelFatiga < 1 || nueva.NivelFatiga > 10 {
		ResponderError(w, http.StatusBadRequest, "el nivel de fatiga debe ser entre 1 y 10")
		return
	}
	if strings.TrimSpace(nueva.Comentarios) == "" {
		ResponderError(w, http.StatusBadRequest, "los comentarios son obligatorios")
		return
	}
	if nueva.FechaEvaluacion.IsZero() {
		nueva.FechaEvaluacion = time.Now()
	}

	creado := s.Storage.CrearEvaluacion(nueva)
	ResponderJSON(w, http.StatusCreated, creado)
}

// BorrarEvaluacion atiende DELETE /api/v1/evaluaciones/{id}
func (s *Server) BorrarEvaluacion(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil || id <= 0 {
		ResponderError(w, http.StatusBadRequest, "id debe ser un numero entero positivo")
		return
	}
	if !s.Storage.BorrarEvaluacion(id) {
		ResponderError(w, http.StatusNotFound, "evaluacion no encontrada")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
