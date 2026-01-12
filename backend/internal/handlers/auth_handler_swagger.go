package handlers

// This file contains Swagger documentation annotations for auth handlers
// Add these annotations to your handler methods in auth_handler.go

/*
Example: Add these annotations above the Register function in auth_handler.go:

// Register godoc
// @Summary Register a new user
// @Description Create a new user account with email and password
// @Tags authentication
// @Accept json
// @Produce json
// @Param request body models.RegisterRequest true "Registration details"
// @Success 201 {object} models.AuthResponse "Successfully registered"
// @Failure 400 {object} map[string]string "Invalid request or validation error"
// @Failure 409 {object} map[string]string "Email already exists"
// @Router /auth/register [post]
func (h *AuthHandler) Register(c *gin.Context) {
	// ... existing code ...
}


Example: Add these annotations above the Login function in auth_handler.go:

// Login godoc
// @Summary User login
// @Description Authenticate user with email and password
// @Tags authentication
// @Accept json
// @Produce json
// @Param request body models.LoginRequest true "Login credentials"
// @Success 200 {object} models.AuthResponse "Successfully authenticated"
// @Failure 400 {object} map[string]string "Invalid request"
// @Failure 401 {object} map[string]string "Invalid credentials"
// @Router /auth/login [post]
func (h *AuthHandler) Login(c *gin.Context) {
	// ... existing code ...
}


Example: Add these annotations above the GetMe function in auth_handler.go:

// GetMe godoc
// @Summary Get current user
// @Description Get the currently authenticated user's information
// @Tags authentication
// @Security BearerAuth
// @Produce json
// @Success 200 {object} models.User "Current user information"
// @Failure 401 {object} map[string]string "Unauthorized"
// @Router /auth/me [get]
func (h *AuthHandler) GetMe(c *gin.Context) {
	// ... existing code ...
}
*/
