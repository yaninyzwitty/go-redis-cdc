package controller

import (
	"fmt"
	"log/slog"
	"net/http"

	"github.com/google/uuid"
	jsoniter "github.com/json-iterator/go"
	"github.com/redis/go-redis/v9"
	"github.com/yaninyzwitty/go-cdc-postgres/internal/repository"
)

// UserController manages users
type UserController struct {
	queries *repository.Queries
	client  *redis.Client
	logger  *slog.Logger
}

// RedisUser wraps the Debezium CDC "after" JSON
type RedisUser struct {
	After *repository.User `json:"after"`
	Op    string           `json:"op"`
}

// NewUserController creates a new controller instance
func NewUserController(q *repository.Queries, rdClient *redis.Client, logger *slog.Logger) *UserController {
	return &UserController{
		queries: q,
		client:  rdClient,
		logger:  logger,
	}
}

// CreateUser handles POST /users
func (c *UserController) CreateUser(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name  string `json:"name"`
		Email string `json:"email"`
	}

	if err := jsoniter.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	user, err := c.queries.CreateUser(r.Context(), repository.CreateUserParams{
		Name:  req.Name,
		Email: req.Email,
	})
	if err != nil {
		http.Error(w, "failed to create user: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	jsoniter.NewEncoder(w).Encode(user)
	c.logger.Info("user created", "user_id", user.ID)

	// // Save to Redis asynchronously
	// go func() {
	// 	key := fmt.Sprintf(`{"id":"%s"}`, user.ID.String())
	// 	ru := RedisUser{After: &user, Op: "c"}
	// 	data, _ := jsoniter.Marshal(ru)
	// 	c.client.Set(r.Context(), key, data, 0)
	// }()
}

// GetUserByID handles GET /users/{id}
func (c *UserController) GetUserByID(w http.ResponseWriter, r *http.Request, idStr string) {
	ctx := r.Context()
	id, err := uuid.Parse(idStr)
	if err != nil {
		http.Error(w, "invalid UUID", http.StatusBadRequest)
		return
	}

	key := fmt.Sprintf(`{"id":"%s"}`, id.String())
	val, err := c.client.Get(ctx, key).Bytes()
	if err == nil {
		// Strip potential binary prefix
		var offset int
		for i, b := range val {
			if b == '{' {
				offset = i
				break
			}
		}
		val = val[offset:]

		var ru RedisUser
		if err := jsoniter.Unmarshal(val, &ru); err == nil && ru.After != nil {
			w.Header().Set("Content-Type", "application/json")
			jsoniter.NewEncoder(w).Encode(ru.After)
			c.logger.Info("served user from Redis", "user_id", id)
			return
		}
		c.logger.Warn("failed to unmarshal Redis value, falling back to DB", "user_id", id, "error", err)
	}

	// Fallback to Postgres
	user, err := c.queries.GetUserByID(ctx, id)
	if err != nil {
		http.Error(w, "user not found: "+err.Error(), http.StatusNotFound)
		return
	}

	// Save back to Redis asynchronously
	go func() {
		ru := RedisUser{After: &user, Op: "c"}
		data, _ := jsoniter.Marshal(ru)
		c.client.Set(ctx, key, data, 0)
	}()

	w.Header().Set("Content-Type", "application/json")
	jsoniter.NewEncoder(w).Encode(user)
	c.logger.Info("served user from DB", "user_id", id)
}

// ListUsers handles GET /users
func (c *UserController) ListUsers(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	users, err := c.queries.ListUsers(ctx)
	if err != nil {
		http.Error(w, "failed to list users: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	jsoniter.NewEncoder(w).Encode(users)
	c.logger.Info("listed all users", "count", len(users))
}

// UpdateUser handles PUT /users/{id}
func (c *UserController) UpdateUser(w http.ResponseWriter, r *http.Request, idStr string) {
	ctx := r.Context()
	id, err := uuid.Parse(idStr)
	if err != nil {
		http.Error(w, "invalid UUID", http.StatusBadRequest)
		return
	}

	var req struct {
		Name  string `json:"name"`
		Email string `json:"email"`
	}

	if err := jsoniter.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	user, err := c.queries.UpdateUser(ctx, repository.UpdateUserParams{
		ID:    id,
		Name:  req.Name,
		Email: req.Email,
	})
	if err != nil {
		http.Error(w, "failed to update user: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Update Redis cache asynchronously
	// go func() {
	// 	key := fmt.Sprintf(`{"id":"%s"}`, id.String())
	// 	ru := RedisUser{After: &user, Op: "u"}
	// 	data, _ := jsoniter.Marshal(ru)
	// 	c.client.Set(ctx, key, data, 0)
	// }()

	w.Header().Set("Content-Type", "application/json")
	jsoniter.NewEncoder(w).Encode(user)
	c.logger.Info("user updated", "user_id", id)
}

// DeleteUser handles DELETE /users/{id}
func (c *UserController) DeleteUser(w http.ResponseWriter, r *http.Request, idStr string) {
	ctx := r.Context()
	id, err := uuid.Parse(idStr)
	if err != nil {
		http.Error(w, "invalid UUID", http.StatusBadRequest)
		return
	}

	if err := c.queries.DeleteUser(ctx, id); err != nil {
		http.Error(w, "failed to delete user: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Remove from Redis asynchronously
	// go func() {
	// 	key := fmt.Sprintf(`{"id":"%s"}`, id.String())
	// 	c.client.Del(ctx, key)
	// }()

	w.WriteHeader(http.StatusNoContent)
	c.logger.Info("user deleted", "user_id", id)
}
