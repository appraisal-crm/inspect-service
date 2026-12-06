package handler

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type confirmPhotoDTO struct {
	Key string `json:"s3_key"`
}

type photoDownloadResponse struct {
	URL string `json:"url"`
}

// ConfirmPhoto godoc
// @Summary Attach a photo after verifying that its bytes were uploaded
// @Tags inspections
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Inspection ID"
// @Param body body confirmPhotoDTO true "Uploaded object key"
// @Success 200 {object} domain.Photo
// @Failure 422 {object} errorResponse
// @Router /inspections/{id}/photos/confirm [post]
func (h *inspectionHandler) ConfirmPhoto(w http.ResponseWriter, r *http.Request) {
	id, ok := h.authorizedInspection(w, r)
	if !ok {
		return
	}
	var input confirmPhotoDTO
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&input); err != nil || input.Key == "" {
		respondError(w, http.StatusBadRequest, "invalid photo key")
		return
	}
	photo, err := h.svc.ConfirmPhoto(r.Context(), id, input.Key)
	if err != nil {
		writeServiceError(w, err, "failed to confirm photo")
		return
	}
	respondJSON(w, http.StatusOK, photo)
}

// PhotoDownload godoc
// @Summary Get a short-lived URL for an inspection photo
// @Tags inspections
// @Produce json
// @Security BearerAuth
// @Param id path string true "Inspection ID"
// @Param photoID path string true "Photo ID"
// @Success 200 {object} photoDownloadResponse
// @Router /inspections/{id}/photos/{photoID} [get]
func (h *inspectionHandler) PhotoDownload(w http.ResponseWriter, r *http.Request) {
	id, ok := h.authorizedInspection(w, r)
	if !ok {
		return
	}
	photoID, err := uuid.Parse(chi.URLParam(r, "photoID"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid photo id")
		return
	}
	url, err := h.svc.PhotoDownload(r.Context(), id, photoID)
	if err != nil {
		writeServiceError(w, err, "failed to download photo")
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	respondJSON(w, http.StatusOK, photoDownloadResponse{URL: url})
}

func (h *inspectionHandler) authorizedInspection(w http.ResponseWriter, r *http.Request) (uuid.UUID, bool) {
	id, ok := parseID(w, r)
	if !ok {
		return uuid.Nil, false
	}
	insp, err := h.svc.GetByID(r.Context(), id)
	if err != nil {
		writeServiceError(w, err, "failed to get inspection")
		return uuid.Nil, false
	}
	if !canAccess(r.Context(), insp) {
		respondError(w, http.StatusForbidden, "forbidden")
		return uuid.Nil, false
	}
	return id, true
}
