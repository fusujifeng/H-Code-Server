package router

import (
	"github.com/gin-gonic/gin"
	"h-code-server/config"
	"h-code-server/internal/pair"
	"h-code-server/internal/ws"
)

func Setup(cfg *config.Config) *gin.Engine {
	r := gin.Default()

	pairMgr := pair.NewPairManager(cfg.Pair.CodeLength, cfg.Pair.ExpireSeconds)
	hub := ws.NewHub(cfg, pairMgr)
	go hub.Run()

	r.GET("/api/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	r.GET("/ws", func(c *gin.Context) {
		hub.HandleWebSocket(c)
	})

	return r
}
