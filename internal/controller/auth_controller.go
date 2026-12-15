package controller

import (
	"github.com/gofiber/fiber/v3"
	"github.com/mrbayss/Go-Commerce/internal/middleware"
	"github.com/mrbayss/Go-Commerce/internal/model"
	"github.com/mrbayss/Go-Commerce/internal/model/response"
	"github.com/mrbayss/Go-Commerce/internal/service"
)

type AuthController struct {
	AuthService service.AuthService
}

func NewAuthController(authService service.AuthService) *AuthController {
	return &AuthController{
		AuthService: authService,
	}
}

func (ac *AuthController) SignUp(c fiber.Ctx) error {
	var request model.SignUpReq
	if err := c.Bind().Body(&request); err != nil {
		return err // Let middleware handle bind errors
	}

	res, err := ac.AuthService.SignUp(c.Context(), request)
	if err != nil {
		return err // Let middleware handle all errors
	}

	return response.SuccessResponse(c, "success signup, verify otp send to your mail", res)
}

func (ac *AuthController) VerifyOTP(c fiber.Ctx) error {
	var request model.VerifyOTP
	if err := c.Bind().Body(&request); err != nil {
		return err
	}

	res, err := ac.AuthService.VerifyOTP(c.Context(), request)
	if err != nil {
		return err
	}

	return response.SuccessResponse(c, "OTP verified successfully", res)
}

func (ac *AuthController) ResendOTP(c fiber.Ctx) error {
	var request model.ResendOTPReq
	if err := c.Bind().Body(&request); err != nil {
		return err
	}

	res, err := ac.AuthService.ResendOTP(c.Context(), request)
	if err != nil {
		return err
	}

	return response.SuccessResponse(c, "OTP resent successfully", res)
}

func (ac *AuthController) Login(c fiber.Ctx) error {
	var request model.LoginReq
	if err := c.Bind().Body(&request); err != nil {
		return err
	}

	res, err := ac.AuthService.Login(c.Context(), request)
	if err != nil {
		return err
	}

	return response.SuccessResponse(c, "success login", res)
}

func (ac *AuthController) RefreshToken(c fiber.Ctx) error {
	var request model.RefreshTokenReq
	if err := c.Bind().Body(&request); err != nil {
		return err
	}

	res, err := ac.AuthService.RefreshToken(c.Context(), request)
	if err != nil {
		return err
	}

	return response.SuccessResponse(c, "token refreshed successfully", res)
}

func (ac *AuthController) Logout(c fiber.Ctx) error {
	userID, claims, err := middleware.AuthIdentity(c)
	if err != nil {
		return err
	}

	if err := ac.AuthService.Logout(c.Context(), userID, claims.SessionID, claims.ExpiresAt); err != nil {
		return err
	}

	return response.SuccessResponse(c, "logout successful", nil)
}

func (ac *AuthController) ChangePassword(c fiber.Ctx) error {
	var request model.ChangePasswordReq
	if err := c.Bind().Body(&request); err != nil {
		return err
	}

	userID, claims, err := middleware.AuthIdentity(c)
	if err != nil {
		return err
	}

	if err := ac.AuthService.ChangePassword(c.Context(), userID, claims.SessionID, request); err != nil {
		return err
	}

	return response.SuccessResponse(c, "password changed successfully, please login again", nil)
}
