package helper

import (
	"math"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v2"
)

type Pagination struct {
	Page   int
	Limit  int
	Offset int
	Search string
}

func ParsePagination(ctx *fiber.Ctx) Pagination {
	page, _ := strconv.Atoi(ctx.Query("page", "1"))
	if page <= 0 {
		page = 1
	}

	limit, _ := strconv.Atoi(ctx.Query("limit", "10"))
	if limit <= 0 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}

	return Pagination{
		Page:   page,
		Limit:  limit,
		Offset: (page - 1) * limit,
		Search: strings.TrimSpace(ctx.Query("search", "")),
	}
}

func PaginationMeta(p Pagination, total int) fiber.Map {
	pages := 0
	if total > 0 && p.Limit > 0 {
		pages = int(math.Ceil(float64(total) / float64(p.Limit)))
	}
	if pages == 0 {
		pages = 1
	}

	return fiber.Map{
		"page":       p.Page,
		"limit":      p.Limit,
		"total":      total,
		"pages":      pages,
		"total_page": pages,
		"has_next":   p.Page < pages,
		"has_prev":   p.Page > 1,
		"search":     p.Search,
	}
}
