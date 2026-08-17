package handler

import (
	"net/http"

	"leaderboard/internal/model"
	"leaderboard/pkg/httpx"
)

func (s *Server) registerBoardRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/boards", s.createBoard)
	mux.HandleFunc("GET /api/boards", s.listBoards)
	mux.HandleFunc("GET /api/boards/{id}", s.getBoard)
	mux.HandleFunc("PUT /api/boards/{id}", s.updateBoard)
	mux.HandleFunc("DELETE /api/boards/{id}", s.deleteBoard)
}

type boardRequest struct {
	SeasonID string `json:"season_id"`
	Name     string `json:"name"`
	Type     string `json:"type"`
	Status   string `json:"status"`
}

func (s *Server) createBoard(w http.ResponseWriter, r *http.Request) {
	var req boardRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	board, err := s.svc.CreateBoard(model.Board{
		SeasonID: req.SeasonID,
		Name:     req.Name,
		Type:     req.Type,
		Status:   req.Status,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, board)
}

func (s *Server) listBoards(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.BoardFilter{
		SeasonID: r.URL.Query().Get("season_id"),
		Type:     r.URL.Query().Get("type"),
		Status:   r.URL.Query().Get("status"),
		Keyword:  r.URL.Query().Get("keyword"),
	}
	items, total, err := s.svc.ListBoards(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getBoard(w http.ResponseWriter, r *http.Request) {
	board, err := s.svc.GetBoard(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, board)
}

func (s *Server) updateBoard(w http.ResponseWriter, r *http.Request) {
	var req boardRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	board, err := s.svc.UpdateBoard(r.PathValue("id"), model.Board{
		SeasonID: req.SeasonID,
		Name:     req.Name,
		Type:     req.Type,
		Status:   req.Status,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, board)
}

func (s *Server) deleteBoard(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeleteBoard(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
