package utils

import (
	"errors"
	"fmt"
	"strconv"

	"github.com/gin-gonic/gin"
)

type Pagination struct {
	Page     int `form:"page"`
	PageSize int `form:"page_size"`
}

type StateQueryParams struct {
	Pagination
	Limit      int    `form:"limit"`
	State      uint64 `form:"state"`
	StatusID   uint64 `form:"status_id"`
	SectionID  uint64 `form:"section_id"`
	AssigneeID uint64 `form:"assignee_id"`
	PriorityID uint64 `form:"priority_id"`
	Query      string `form:"search"`
}

type ManagerQueryParams struct {
	Pagination
	Query string `form:"name"`
}

func (p Pagination) Offset() int {
	return (p.Page - 1) * p.PageSize
}

func parseUint64(s string) (uint64, error) {
	return strconv.ParseUint(s, 10, 64)
}

func ParsePagination(c *gin.Context) (Pagination, error) {
	pageStr := c.DefaultQuery("page", "1")
	pageSizeStr := c.DefaultQuery("page_size", "10")

	page, err := strconv.Atoi(pageStr)
	if err != nil || page < 1 {
		return Pagination{}, errors.New("parámetro 'page' inválido: debe ser un número entero positivo")
	}

	pageSize, err := strconv.Atoi(pageSizeStr)
	if err != nil || pageSize < 1 {
		return Pagination{}, errors.New("parámetro 'page_size' inválido: debe ser un número entero positivo")
	}

	return Pagination{Page: page, PageSize: pageSize}, nil
}

func ParseStateQuery(c *gin.Context) (StateQueryParams, error) {
	p, err := ParsePagination(c)
	if err != nil {
		return StateQueryParams{}, err
	}

	limit, err := strconv.Atoi(c.DefaultQuery("limit", "0"))
	if err != nil || limit < 0 {
		return StateQueryParams{}, errors.New("parámetro 'limit' inválido")
	}

	state, err := parseUint64(c.DefaultQuery("state", "0"))
	if err != nil {
		return StateQueryParams{}, errors.New("parámetro 'state' inválido")
	}

	statusID, err := parseUint64(c.DefaultQuery("status_id", "0"))
	if err != nil {
		return StateQueryParams{}, errors.New("parámetro 'status_id' inválido")
	}
	if statusID == 0 && state > 0 {
		statusID = state
	}

	sectionID, err := parseUint64(c.DefaultQuery("section_id", "0"))
	if err != nil {
		return StateQueryParams{}, errors.New("parámetro 'section_id' inválido")
	}

	assigneeID, err := parseUint64(c.DefaultQuery("assignee_id", "0"))
	if err != nil {
		return StateQueryParams{}, errors.New("parámetro 'assignee_id' inválido")
	}

	priorityID, err := parseUint64(c.DefaultQuery("priority_id", "0"))
	if err != nil {
		return StateQueryParams{}, errors.New("parámetro 'priority_id' inválido")
	}

	query, err := NormalizeSearch(c.DefaultQuery("search", ""))
	if err != nil {
		return StateQueryParams{}, fmt.Errorf("parámetro 'search' inválido: %v", err)
	}

	return StateQueryParams{
		Pagination: p,
		Limit:      limit,
		State:      state,
		StatusID:   statusID,
		SectionID:  sectionID,
		AssigneeID: assigneeID,
		PriorityID: priorityID,
		Query:      query,
	}, nil
}
