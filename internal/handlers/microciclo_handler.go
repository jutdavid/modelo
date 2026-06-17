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

// ListarMicrociclos atiende GET /api/v1/microciclos
func (s *Server) ListarMicrociclos(w http.ResponseWriter, r *http.Request) {
	microciclos := s.Storage.ListarMicrociclos()
	ResponderJSON(w, http.StatusOK, microciclos)
}

// ObtenerMicrociclo atiende GET /api/v1/microciclos/{id}
func (s *Server) ObtenerMicrociclo(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil || id <= 0 {
		ResponderError(w, http.StatusBadRequest, "id debe ser un numero entero positivo")
		return
	}
	microciclo, encontrado := s.Storage.BuscarMicrocicloPorID(id)
	if !encontrado {
		ResponderError(w, http.StatusNotFound, "microciclo no encontrado")
		return
	}
	ResponderJSON(w, http.StatusOK, microciclo)
}

// CrearMicrociclo atiende POST /api/v1/microciclos
func (s *Server) CrearMicrociclo(w http.ResponseWriter, r *http.Request) {
	var nuevo models.Microciclo
	if err := json.NewDecoder(r.Body).Decode(&nuevo); err != nil {
		ResponderError(w, http.StatusBadRequest, "JSON invalido: "+err.Error())
		return
	}
	if nuevo.CicloEntrenamientoID <= 0 {
		ResponderError(w, http.StatusBadRequest, "el campo ciclo_entrenamiento_id es obligatorio")
		return
	}
	if strings.TrimSpace(nuevo.EnfoqueEspecifico) == "" {
		ResponderError(w, http.StatusBadRequest, "el campo enfoque_especifico es obligatorio")
		return
	}
	if nuevo.NumeroSemana <= 0 {
		ResponderError(w, http.StatusBadRequest, "numero_semana debe ser mayor a 0")
		return
	}
	if nuevo.FechaInicio.IsZero() {
		nuevo.FechaInicio = time.Now()
	}

	creado := s.Storage.CrearMicrociclo(nuevo)
	ResponderJSON(w, http.StatusCreated, creado)
}

// BorrarMicrociclo atiende DELETE /api/v1/microciclos/{id}
func (s *Server) BorrarMicrociclo(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil || id <= 0 {
		ResponderError(w, http.StatusBadRequest, "id debe ser un numero entero positivo")
		return
	}
	if !s.Storage.BorrarMicrociclo(id) {
		ResponderError(w, http.StatusNotFound, "microciclo no encontrado")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
