package handler

import (
	"net/http"
	"strconv"

	"leaderboard/internal/model"
	"leaderboard/pkg/httpx"
)

func (s *Server) registerEntryRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/entries", s.createEntry)
	mux.HandleFunc("GET /api/entries", s.listEntries)
	mux.HandleFunc("GET /api/entries/{id}", s.getEntry)
	mux.HandleFunc("PUT /api/entries/{id}", s.updateEntry)
	mux.HandleFunc("DELETE /api/entries/{id}", s.deleteEntry)
	mux.HandleFunc("POST /api/entries/{id}/score", s.addScore)
	mux.HandleFunc("GET /api/boards/{id}/top", s.topEntries)
}

type entryRequest struct {
	BoardID string `json:"board_id"`
	Player  string `json:"player"`
}

func (s *Server) createEntry(w http.ResponseWriter, r *http.Request) {
	var req entryRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	entry, err := s.svc.CreateEntry(model.Entry{BoardID: req.BoardID, Player: req.Player})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, entry)
}

func (s *Server) listEntries(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.EntryFilter{
		BoardID: r.URL.Query().Get("board_id"),
		Keyword: r.URL.Query().Get("keyword"),
	}
	items, total, err := s.svc.ListEntries(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getEntry(w http.ResponseWriter, r *http.Request) {
	entry, err := s.svc.GetEntry(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, entry)
}

func (s *Server) updateEntry(w http.ResponseWriter, r *http.Request) {
	var req entryRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	entry, err := s.svc.UpdateEntry(r.PathValue("id"), model.Entry{Player: req.Player})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, entry)
}

func (s *Server) deleteEntry(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeleteEntry(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

type addScoreRequest struct {
	Delta int64 `json:"delta"`
}

func (s *Server) addScore(w http.ResponseWriter, r *http.Request) {
	var req addScoreRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	entry, err := s.svc.AddScore(r.PathValue("id"), req.Delta)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, entry)
}

func (s *Server) topEntries(w http.ResponseWriter, r *http.Request) {
	topN := s.topN()
	if v := r.URL.Query().Get("top"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			topN = n
		}
	}
	items, err := s.svc.TopEntries(r.PathValue("id"), topN)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, items)
}
