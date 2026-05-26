package server

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/patrickmn/go-cache"
	"github.com/pudinazhar/go-prayer/prayer"
)

type Handler struct {
	cache *cache.Cache
}

func NewHandler(c *cache.Cache) *Handler {
	return &Handler{cache: c}
}

func (h *Handler) Today(c *gin.Context) {

	key := "today"

	if cached, found := h.cache.Get(key); found {
		c.JSON(http.StatusOK, cached)
		return
	}

	p, err := prayer.New(prayer.Config{
		Location: prayer.Locations["jakarta"],
		Method:   prayer.Kemenag,
		Madhab:   prayer.Shafi,
	})

	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	s, _ := p.GetSchedule(time.Now())

	resp := gin.H{
		"imsak":   s.Imsak.Format("15:04"),
		"fajr":    s.Fajr.Format("15:04"),
		"sunrise": s.Sunrise.Format("15:04"),
		"duha":    s.Duha.Format("15:04"),
		"dhuhr":   s.Dhuhr.Format("15:04"),
		"asr":     s.Asr.Format("15:04"),
		"maghrib": s.Maghrib.Format("15:04"),
		"isha":    s.Isha.Format("15:04"),
	}

	h.cache.Set(key, resp, cache.DefaultExpiration)

	c.JSON(http.StatusOK, resp)
}

func (h *Handler) Month(c *gin.Context) {

	key := "month"

	if cached, found := h.cache.Get(key); found {
		c.JSON(http.StatusOK, cached)
		return
	}

	p, err := prayer.New(prayer.Config{
		Location: prayer.Locations["jakarta"],
		Method:   prayer.Kemenag,
		Madhab:   prayer.Shafi,
	})

	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	var result []gin.H

	now := time.Now()

	for i := 0; i < 30; i++ {

		date := now.AddDate(0, 0, i)

		s, _ := p.GetSchedule(date)

		result = append(result, gin.H{
			"date":    date.Format("2006-01-02"),
			"fajr":    s.Fajr.Format("15:04"),
			"sunrise": s.Sunrise.Format("15:04"),
			"dhuhr":   s.Dhuhr.Format("15:04"),
			"asr":     s.Asr.Format("15:04"),
			"maghrib": s.Maghrib.Format("15:04"),
			"isha":    s.Isha.Format("15:04"),
		})
	}

	h.cache.Set(key, result, cache.DefaultExpiration)

	c.JSON(http.StatusOK, result)
}
