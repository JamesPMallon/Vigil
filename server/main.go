package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

type DomainWithStatus struct {
	Domain
	Status *DomainStatus `json:"status"`
}

func main() {
	config := LoadConfig()

	// Initialize database
	db, err := NewDatabase(config.DBPath)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	// Initialize auth service
	authService := NewAuthService(db, config.JWTSecret)

	// Initialize WebSocket hub
	hub := NewHub()
	go hub.Run()

	// Initialize monitor
	monitor := NewMonitor(db, hub)
	monitor.Start()
	defer monitor.Stop()

	// Initialize Gin router
	router := gin.Default()

	// CORS configuration
	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"}, // Restrict in production
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	// Auth routes (public)
	auth := router.Group("/api/auth")
	{
		auth.POST("/register", handleRegister(authService))
		auth.POST("/login", handleLogin(authService))
	}

	// Protected API routes
	api := router.Group("/api")
	api.Use(authService.AuthMiddleware())
	{
		// Domain routes
		api.GET("/domains", handleGetDomains(db))
		api.POST("/domains", handleAddDomain(db, monitor))
		api.PUT("/domains/:id", handleUpdateDomain(db, monitor))
		api.DELETE("/domains/:id", handleDeleteDomain(db))
		api.POST("/domains/:id/check", handleCheckDomainNow(monitor))
		api.GET("/domains/:id/history", handleGetDomainHistory(db))

		// Group routes
		api.GET("/groups", handleGetGroups(db))
		api.GET("/groups/public", handleGetPublicGroups(db))
		api.POST("/groups", handleCreateGroup(db))
		api.PUT("/groups/:id", handleUpdateGroup(db))
		api.DELETE("/groups/:id", handleDeleteGroup(db))
		api.GET("/groups/:id/domains", handleGetGroupDomains(db))

		// Subscription routes
		api.GET("/subscriptions", handleGetSubscriptions(db))
		api.POST("/groups/:id/subscribe", handleSubscribeToGroup(db))
		api.DELETE("/groups/:id/subscribe", handleUnsubscribeFromGroup(db))

		// WebSocket
		api.GET("/ws", ServeWS(hub, authService))
	}

	// Start server
	addr := ":" + config.ServerPort
	log.Printf("Server starting on %s", addr)
	if err := router.Run(addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

// Auth handlers
func handleRegister(authService *AuthService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req RegisterRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		user, err := authService.Register(req.Email, req.Password)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		token, err := authService.GenerateToken(user)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate token"})
			return
		}

		c.JSON(http.StatusCreated, AuthResponse{
			Token: token,
			User:  *user,
		})
	}
}

func handleLogin(authService *AuthService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req LoginRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		user, err := authService.Login(req.Email, req.Password)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
			return
		}

		token, err := authService.GenerateToken(user)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate token"})
			return
		}

		c.JSON(http.StatusOK, AuthResponse{
			Token: token,
			User:  *user,
		})
	}
}

// Domain handlers
func handleGetDomains(db *Database) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := GetUserID(c)
		domains, err := db.GetDomainsByUserID(userID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		result := make([]DomainWithStatus, len(domains))
		for i, domain := range domains {
			status, err := db.GetLatestStatus(domain.ID)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}
			result[i] = DomainWithStatus{
				Domain: domain,
				Status: status,
			}
		}

		c.JSON(http.StatusOK, result)
	}
}

func handleAddDomain(db *Database, monitor *Monitor) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := GetUserID(c)

		var req struct {
			Domain        string  `json:"domain" binding:"required"`
			DisplayName   *string `json:"displayName"`
			GroupID       *int64  `json:"groupId"`
			CheckInterval int     `json:"checkInterval" binding:"required,min=60"`
		}

		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// If groupID is provided, verify it belongs to the user
		if req.GroupID != nil {
			group, err := db.GetGroupByID(*req.GroupID)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}
			if group == nil || group.UserID != userID {
				c.JSON(http.StatusBadRequest, gin.H{"error": "invalid group"})
				return
			}
		}

		domain, err := db.AddDomain(userID, req.Domain, req.DisplayName, req.GroupID, req.CheckInterval)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		// Trigger immediate check
		go monitor.CheckNow(domain.ID)

		c.JSON(http.StatusCreated, domain)
	}
}

func handleUpdateDomain(db *Database, monitor *Monitor) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := GetUserID(c)
		domainID := c.Param("id")

		var req struct {
			Domain        string  `json:"domain" binding:"required"`
			DisplayName   *string `json:"displayName"`
			GroupID       *int64  `json:"groupId"`
			CheckInterval int     `json:"checkInterval" binding:"required,min=60"`
		}

		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// Verify domain belongs to user
		var id int64
		fmt.Sscanf(domainID, "%d", &id)
		domain, err := db.GetDomainByID(id)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		if domain == nil || domain.UserID != userID {
			c.JSON(http.StatusNotFound, gin.H{"error": "domain not found"})
			return
		}

		// If groupID is provided, verify it belongs to the user
		if req.GroupID != nil {
			group, err := db.GetGroupByID(*req.GroupID)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}
			if group == nil || group.UserID != userID {
				c.JSON(http.StatusBadRequest, gin.H{"error": "invalid group"})
				return
			}
		}

		if err := db.UpdateDomain(id, req.Domain, req.DisplayName, req.GroupID, req.CheckInterval); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		// Trigger immediate check
		go monitor.CheckNow(id)

		c.JSON(http.StatusOK, gin.H{"message": "domain updated"})
	}
}

func handleDeleteDomain(db *Database) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := GetUserID(c)
		domainID := c.Param("id")

		var id int64
		fmt.Sscanf(domainID, "%d", &id)

		// Verify domain belongs to user
		domain, err := db.GetDomainByID(id)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		if domain == nil || domain.UserID != userID {
			c.JSON(http.StatusNotFound, gin.H{"error": "domain not found"})
			return
		}

		if err := db.DeleteDomain(id); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "domain deleted"})
	}
}

func handleCheckDomainNow(monitor *Monitor) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := GetUserID(c)
		domainID := c.Param("id")

		var id int64
		fmt.Sscanf(domainID, "%d", &id)

		// Verify domain belongs to user
		domain, err := monitor.db.GetDomainByID(id)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		if domain == nil || domain.UserID != userID {
			c.JSON(http.StatusNotFound, gin.H{"error": "domain not found"})
			return
		}

		if err := monitor.CheckNow(id); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "check initiated"})
	}
}

func handleGetDomainHistory(db *Database) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := GetUserID(c)
		domainID := c.Param("id")

		var id int64
		fmt.Sscanf(domainID, "%d", &id)

		// Verify domain belongs to user
		domain, err := db.GetDomainByID(id)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		if domain == nil || domain.UserID != userID {
			c.JSON(http.StatusNotFound, gin.H{"error": "domain not found"})
			return
		}

		statuses, err := db.GetDomainStatuses(id, 50)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, statuses)
	}
}

// Group handlers
func handleGetGroups(db *Database) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := GetUserID(c)
		groups, err := db.GetGroupsByUserID(userID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, groups)
	}
}

func handleGetPublicGroups(db *Database) gin.HandlerFunc {
	return func(c *gin.Context) {
		groups, err := db.GetPublicGroups()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, groups)
	}
}

func handleCreateGroup(db *Database) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := GetUserID(c)

		var req struct {
			Name     string `json:"name" binding:"required"`
			IsPublic bool   `json:"isPublic"`
		}

		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		group, err := db.CreateGroup(userID, req.Name, req.IsPublic)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusCreated, group)
	}
}

func handleUpdateGroup(db *Database) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := GetUserID(c)
		groupID := c.Param("id")

		var req struct {
			Name     string `json:"name" binding:"required"`
			IsPublic bool   `json:"isPublic"`
		}

		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// Verify group belongs to user
		var id int64
		fmt.Sscanf(groupID, "%d", &id)
		group, err := db.GetGroupByID(id)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		if group == nil || group.UserID != userID {
			c.JSON(http.StatusNotFound, gin.H{"error": "group not found"})
			return
		}

		if err := db.UpdateGroup(id, req.Name, req.IsPublic); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "group updated"})
	}
}

func handleDeleteGroup(db *Database) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := GetUserID(c)
		groupID := c.Param("id")

		var id int64
		fmt.Sscanf(groupID, "%d", &id)

		// Verify group belongs to user
		group, err := db.GetGroupByID(id)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		if group == nil || group.UserID != userID {
			c.JSON(http.StatusNotFound, gin.H{"error": "group not found"})
			return
		}

		if err := db.DeleteGroup(id); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "group deleted"})
	}
}

func handleGetGroupDomains(db *Database) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := GetUserID(c)
		groupID := c.Param("id")

		var id int64
		fmt.Sscanf(groupID, "%d", &id)

		// Verify group exists and is either owned by user or public
		group, err := db.GetGroupByID(id)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		if group == nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "group not found"})
			return
		}

		// Allow access if user owns the group or if it's public and user is subscribed
		if group.UserID != userID {
			if !group.IsPublic {
				c.JSON(http.StatusForbidden, gin.H{"error": "access denied"})
				return
			}
			subscribed, err := db.IsUserSubscribed(userID, id)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}
			if !subscribed {
				c.JSON(http.StatusForbidden, gin.H{"error": "not subscribed to this group"})
				return
			}
		}

		domains, err := db.GetDomainsByGroupID(id)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		result := make([]DomainWithStatus, len(domains))
		for i, domain := range domains {
			status, err := db.GetLatestStatus(domain.ID)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}
			result[i] = DomainWithStatus{
				Domain: domain,
				Status: status,
			}
		}

		c.JSON(http.StatusOK, result)
	}
}

// Subscription handlers
func handleGetSubscriptions(db *Database) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := GetUserID(c)
		subscriptions, err := db.GetUserSubscriptions(userID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, subscriptions)
	}
}

func handleSubscribeToGroup(db *Database) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := GetUserID(c)
		groupID := c.Param("id")

		var id int64
		fmt.Sscanf(groupID, "%d", &id)

		// Verify group exists and is public
		group, err := db.GetGroupByID(id)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		if group == nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "group not found"})
			return
		}
		if !group.IsPublic {
			c.JSON(http.StatusForbidden, gin.H{"error": "cannot subscribe to private group"})
			return
		}

		// Check if already subscribed
		subscribed, err := db.IsUserSubscribed(userID, id)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		if subscribed {
			c.JSON(http.StatusBadRequest, gin.H{"error": "already subscribed"})
			return
		}

		subscription, err := db.SubscribeToGroup(userID, id)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusCreated, subscription)
	}
}

func handleUnsubscribeFromGroup(db *Database) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := GetUserID(c)
		groupID := c.Param("id")

		var id int64
		fmt.Sscanf(groupID, "%d", &id)

		// Check if subscribed
		subscribed, err := db.IsUserSubscribed(userID, id)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		if !subscribed {
			c.JSON(http.StatusBadRequest, gin.H{"error": "not subscribed"})
			return
		}

		if err := db.UnsubscribeFromGroup(userID, id); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "unsubscribed"})
	}
}
