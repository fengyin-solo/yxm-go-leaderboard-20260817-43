package handler

import (
	"net/http"
	"time"

	"leaderboard/internal/model"
	"leaderboard/pkg/httpx"
)

func (s *Server) registerSeasonRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/seasons", s.createSeason)
	mux.HandleFunc("GET /api/seasons", s.listSeasons)
	mux.HandleFunc("GET /api/seasons/{id}", s.getSeason)
	mux.HandleFunc("PUT /api/seasons/{id}", s.updateSeason)
	mux.HandleFunc("DELETE /api/seasons/{id}", s.deleteSeason)
	mux.HandleFunc("GET /api/seasons/{id}/stats", s.seasonStats)
}

type seasonRequest struct {
	Name    string     `json:"name"`
	StartAt *time.Time `json:"start_at"`
	EndAt   *time.Time `json:"end_at"`
	Status  string     `json:"status"`
}

func (s *Server) createSeason(w http.ResponseWriter, r *http.Request) {
	var req seasonRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	season := model.Season{Name: req.Name, Status: req.Status}
	if req.StartAt != nil {
		season.StartAt = *req.StartAt
	}
	if req.EndAt != nil {
		season.EndAt = *req.EndAt
	}
	created, err := s.svc.CreateSeason(season)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, created)
}

func (s *Server) listSeasons(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	items, total, err := s.svc.ListSeasons(pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getSeason(w http.ResponseWriter, r *http.Request) {
	season, err := s.svc.GetSeason(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, season)
}

func (s *Server) updateSeason(w http.ResponseWriter, r *http.Request) {
	var req seasonRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	input := model.Season{Name: req.Name, Status: req.Status}
	if req.StartAt != nil {
		input.StartAt = *req.StartAt
	}
	if req.EndAt != nil {
		input.EndAt = *req.EndAt
	}
	updated, err := s.svc.UpdateSeason(r.PathValue("id"), input)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, updated)
}

func (s *Server) deleteSeason(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeleteSeason(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

func (s *Server) seasonStats(w http.ResponseWriter, r *http.Request) {
	stats, err := s.svc.SeasonStats(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, stats)
}
