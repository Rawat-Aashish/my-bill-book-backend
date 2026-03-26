package dto

import "time"

type SignupRequest struct {
	BusinessName   string   `json:"business_name"`
	Email          string   `json:"email"`
	Password       string   `json:"password"`
	ContactNumbers []string `json:"contact_numbers"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LogoutResponse struct {
	Message string `json:"message"`
}

type AuthUserResponse struct {
	ID            uint    `json:"id"`
	BusinessName  string  `json:"business_name"`
	Email         string  `json:"email"`
	PhoneNumber1  string  `json:"phone_number_1"`
	PhoneNumber2  *string `json:"phone_number_2,omitempty"`
	BusinessImage *string `json:"img_path,omitempty"`
}

type AuthResponse struct {
	Token     string           `json:"token"`
	ExpiresAt time.Time        `json:"expires_at"`
	User      AuthUserResponse `json:"user"`
}
