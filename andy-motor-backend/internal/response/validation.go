package response

import (
	"errors"
	"net/http"
	"reflect"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
)

// Nama field di pesan error memakai nama JSON (qty), bukan nama struct Go (Qty).
func init() {
	if v, ok := binding.Validator.Engine().(*validator.Validate); ok {
		v.RegisterTagNameFunc(func(f reflect.StructField) string {
			name := strings.SplitN(f.Tag.Get("json"), ",", 2)[0]
			if name == "-" {
				return ""
			}
			return name
		})
	}
}

func fieldMessage(fe validator.FieldError) string {
	switch fe.Tag() {
	case "required":
		return "Wajib diisi"
	case "min", "gte":
		if fe.Kind() == reflect.String {
			return "Minimal " + fe.Param() + " karakter"
		}
		return "Minimal " + fe.Param()
	case "max", "lte":
		if fe.Kind() == reflect.String {
			return "Maksimal " + fe.Param() + " karakter"
		}
		return "Maksimal " + fe.Param()
	case "gt":
		return "Harus lebih dari " + fe.Param()
	case "oneof":
		return "Harus salah satu dari: " + strings.ReplaceAll(fe.Param(), " ", ", ")
	case "email":
		return "Format email tidak valid"
	default:
		return "Nilai tidak valid"
	}
}

// ValidationError dipakai untuk error dari ShouldBindJSON/ShouldBindQuery.
//   - Kegagalan tag binding  -> 422 + peta field -> pesan
//   - JSON rusak / tipe salah -> 400 tanpa membocorkan detail internal
func ValidationError(c *gin.Context, err error) {
	var verrs validator.ValidationErrors
	if !errors.As(err, &verrs) {
		BadRequest(c, "Format request tidak valid")
		return
	}
	details := make(map[string]string, len(verrs))
	for _, fe := range verrs {
		details[fe.Field()] = fieldMessage(fe)
	}
	c.JSON(http.StatusUnprocessableEntity, Response{
		Success: false,
		Message: "Kesalahan validasi data",
		Data:    nil,
		Errors:  details,
	})
}
