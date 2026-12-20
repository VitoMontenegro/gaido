package handlers

import (
	"strings"

	"github.com/vitomonte/experts-tourister/internal/apperrors"
)

func mediaUploadError(err error) *apperrors.AppError {
	if err == nil {
		return apperrors.ErrValidation
	}
	msg := strings.ToLower(err.Error())
	switch {
	case strings.Contains(msg, "file too large"):
		return apperrors.New("VALIDATION_ERROR", "Файл занадто великий. Зменште розмір зображення та спробуйте ще раз.", 400)
	case strings.Contains(msg, "image dimensions too large"):
		return apperrors.New("VALIDATION_ERROR", "Зображення має занадто велику роздільну здатність.", 400)
	case strings.Contains(msg, "unknown file type"), strings.Contains(msg, "unsupported mime"):
		return apperrors.New("VALIDATION_ERROR", "Непідтримуваний формат файлу. Використовуйте JPG, PNG або WebP.", 400)
	default:
		return apperrors.ErrValidation
	}
}
